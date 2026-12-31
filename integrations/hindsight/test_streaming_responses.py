"""Exercise Hindsight's actual provider factory, OpenAI SSE decoder and retry loop offline."""

import asyncio
import json
import unittest
from contextlib import asynccontextmanager

import httpx
from hindsight_api.engine.llm_interface import (
    OutputTooLongError,
    ProviderContentPolicyError,
)
from hindsight_api.engine.llm_wrapper import LLMProvider
from hindsight_api.engine.providers.openai_responses_llm import RetryableResponsesError
from magpie_extensions.streaming_responses import StreamingResponsesLLM
from openai import AsyncOpenAI, AuthenticationError
from pydantic import BaseModel


class Verdict(BaseModel):
    value: int


def message(value=7, phase="final_answer"):
    return {
        "type": "message",
        "id": f"m{value}",
        "role": "assistant",
        "phase": phase,
        "status": "completed",
        "content": [{"type": "output_text", "text": json.dumps({"value": value}), "annotations": []}],
    }


def terminal(*items, status="completed", kind=None, **kwargs):
    return {
        "type": kind or f"response.{status}",
        "response": dict(
            id="r",
            object="response",
            model="synthetic",
            status=status,
            output=list(items),
            usage={"input_tokens": 13, "output_tokens": 8, "output_tokens_details": {"reasoning_tokens": 3}},
            **kwargs,
        ),
    }


def item_done(index, item):
    return {"type": "response.output_item.done", "output_index": index, "item": item}


DELTA = {"type": "response.output_text.delta", "output_index": 0, "delta": '{"value":1}'}


class Events(httpx.AsyncByteStream):
    def __init__(self, *events):
        self.events = events
        self.closed = False
        self.waiting = asyncio.Event()

    async def __aiter__(self):
        for event in self.events:
            if event == "stall":
                self.waiting.set()
                while True:
                    yield b': keepalive\n\ndata: {"type":"response.in_progress"}\n\n'
                    await asyncio.sleep(0.005)
            elif isinstance(event, Exception):
                raise event
            elif isinstance(event, bytes):
                yield event
            else:
                data = b"data: " + json.dumps(event).encode() + b"\n\n"
                yield data[:9]
                yield data[9:]

    async def aclose(self):
        self.closed = True


class StreamingTests(unittest.IsolatedAsyncioTestCase):
    async def asyncSetUp(self):
        self.queue = []
        self.requests = []
        self.wrapper = LLMProvider(
            provider="magpie_extensions.streaming_responses:StreamingResponsesLLM",
            api_key="synthetic",
            base_url="https://test.invalid/v1",
            model="group/hindsight-long",
            extra_body={"stream": False, "store": True, "text": {"verbosity": "low"}},
            timeout=3,
        )
        self.addAsyncCleanup(self.wrapper.cleanup)
        self.provider = self.wrapper._provider_impl
        self.assertIsInstance(self.provider, StreamingResponsesLLM)
        await self.provider.cleanup()
        self.provider._client = AsyncOpenAI(
            api_key="synthetic",
            base_url="https://test.invalid/v1",
            max_retries=0,
            http_client=httpx.AsyncClient(transport=httpx.MockTransport(self.request)),
        )

    def request(self, request):
        self.assertEqual(request.url.path, "/v1/responses")
        self.requests.append(json.loads(request.content))
        stream = self.queue.pop(0)
        if isinstance(stream, httpx.Response):
            return stream
        return httpx.Response(200, headers={"content-type": "text/event-stream"}, stream=stream)

    async def call(self, *streams, retries=0, **kwargs):
        self.queue.extend(streams)
        return await self.provider.call(
            messages=[{"role": "user", "content": "Return JSON"}],
            response_format=Verdict,
            max_retries=retries,
            initial_backoff=0,
            max_backoff=0,
            **kwargs,
        )

    async def test_full_response_is_authoritative(self):
        reasoning = {"type": "reasoning", "id": "rs", "summary": []}
        stream = Events(
            {"type": "response.reasoning_summary_text.delta", "delta": "thinking"},
            DELTA,
            terminal(reasoning, message(2, "commentary"), message()),
        )
        result = await self.call(stream, strict_schema=True, scope="consolidation")
        self.assertEqual(result.content, Verdict(value=7))
        self.assertEqual(
            (result.usage.input_tokens, result.usage.output_tokens, result.usage.thoughts_tokens), (13, 5, 3)
        )
        (body,) = self.requests
        self.assertTrue(body["stream"])
        self.assertFalse(body["store"])
        self.assertEqual(body["model"], "group/hindsight-long")
        self.assertEqual(body["text"]["format"]["type"], "json_schema")
        self.assertTrue(body["text"]["format"]["strict"])
        self.assertEqual(body["text"]["verbosity"], "low")
        self.assertTrue(stream.closed)

    async def test_dedup_uses_fast_cheap_only(self):
        await self.call(Events(terminal(message())), scope="consolidation_dedup")
        await self.call(Events(terminal(message())), scope="consolidation")
        self.assertEqual([r["model"] for r in self.requests], ["group/fast-cheap", "group/hindsight-long"])

    async def test_rebuild_only_complete_items_in_order(self):
        result = await self.call(
            Events(item_done(1, message(7, None)), item_done(0, message(1, None)), terminal()),
            scope="consolidation_dedup",
        )
        self.assertEqual(result.content, Verdict(value=7))
        self.assertEqual(self.requests[0]["text"]["format"]["type"], "json_object")
        for events in [
            [item_done(1, message())],
            [item_done(0, message())] * 2,
            [item_done(0, message()), {**DELTA, "output_index": 1}],
            [DELTA],
        ]:
            with self.assertRaises(RetryableResponsesError):
                await self.call(Events(*events, terminal()))

    async def test_missing_terminal_never_delivers_even_valid_json(self):
        for end in [b"", b"data: [DONE]\n\n", httpx.ReadError("disconnected")]:
            stream = Events(DELTA, item_done(0, message()), end)
            with self.assertRaises(RetryableResponsesError):
                await self.call(stream)
            self.assertTrue(stream.closed)

    async def test_incomplete_and_failed_responses(self):
        for reason, error in [
            ("max_output_tokens", OutputTooLongError),
            ("content_filter", ProviderContentPolicyError),
        ]:
            for kind in ["response.incomplete", "response.completed"]:
                with self.assertRaises(error):
                    await self.call(
                        Events(
                            terminal(
                                message(),
                                kind=kind,
                                status="incomplete",
                                incomplete_details={"reason": reason},
                            )
                        ),
                        retries=1,
                    )
        with self.assertRaises(RuntimeError):
            await self.call(Events(terminal(message(), status="incomplete")))
        with self.assertRaises(RetryableResponsesError):
            await self.call(
                Events(terminal(status="failed", error={"code": "server_error", "message": "busy"}))
            )
        self.assertEqual(len(self.requests), 6)

    async def test_retry_releases_permit_and_starts_fresh(self):
        history = []

        @asynccontextmanager
        async def permit():
            history.append("enter")
            try:
                yield
            finally:
                history.append("exit")

        first = Events(
            item_done(0, message(1)), {"error": {"code": "rate_limit_exceeded", "message": "busy"}}
        )
        result = await self.call(
            first, Events(item_done(0, message()), terminal()), retries=1, attempt_context=permit
        )
        self.assertEqual(history, ["enter", "exit"] * 2)
        self.assertEqual(self.requests[0], self.requests[1])
        self.assertEqual(result.content, Verdict(value=7))
        self.assertTrue(first.closed)

    async def test_no_retry_for_auth_refusal_or_tools(self):
        with self.assertRaises(AuthenticationError):
            await self.call(httpx.Response(401, json={"error": {"message": "unauthorized"}}), retries=1)
        with self.assertRaises(ProviderContentPolicyError):
            await self.call(Events({"type": "response.refusal.delta", "delta": "blocked"}), retries=1)
        with self.assertRaises(RuntimeError):
            await self.call(
                Events(terminal({"type": "function_call", "name": "unexpected"}, message())), retries=1
            )
        with self.assertRaises(RuntimeError):
            await self.call(Events({"type": "error", "code": "invalid_request_error"}), retries=1)
        self.assertEqual(len(self.requests), 4)

    async def test_heartbeat_cannot_extend_idle_or_wall_deadline(self):
        self.provider.idle_seconds = 0.04
        stream = Events(DELTA, "stall")
        with self.assertRaises(RetryableResponsesError):
            await asyncio.wait_for(self.call(stream), 1)
        self.assertTrue(stream.closed)
        self.provider.timeout = 0.04
        stream = Events("stall")
        with self.assertRaises(TimeoutError):
            await self.call(stream)
        self.assertTrue(stream.closed)

    async def test_progress_extends_idle_but_not_attempt(self):
        class Generating(Events):
            async def __aiter__(self):
                for _ in range(7):
                    async for chunk in Events(DELTA):
                        yield chunk
                    await asyncio.sleep(0.025)
                async for chunk in super().__aiter__():
                    yield chunk

        self.provider.idle_seconds = 0.12
        result = await self.call(Generating(terminal(message())))
        self.assertEqual(result.content, Verdict(value=7))
        self.provider.timeout = 0.09
        with self.assertRaises(TimeoutError):
            await self.call(Generating(terminal(message())))

    async def test_error_body_is_not_in_retry_log(self):
        event = {"error": {"code": "server_error", "message": "synthetic-private-payload"}}
        with (
            self.assertLogs("hindsight_api.engine.providers.openai_responses_llm") as log,
            self.assertRaises(RetryableResponsesError),
        ):
            await self.call(Events(event))
        self.assertNotIn("synthetic-private-payload", str(log.output))

    async def test_commentary_alone_is_not_an_answer(self):
        with self.assertRaises(RetryableResponsesError):
            await self.call(Events(terminal(message(1, "commentary"))))

    async def test_distinct_streams_do_not_share_output(self):
        a = Events(item_done(0, message(1)), "stall")
        task = asyncio.create_task(self.call(a))
        await asyncio.wait_for(a.waiting.wait(), 1)
        try:
            result = await self.call(Events(item_done(0, message(9)), terminal()))
            self.assertEqual(result.content, Verdict(value=9))
        finally:
            task.cancel()
            with self.assertRaises(asyncio.CancelledError):
                await task

    async def test_cancel_closes_without_retry(self):
        stream = Events(DELTA, "stall")
        task = asyncio.create_task(self.call(stream, retries=2))
        await asyncio.wait_for(stream.waiting.wait(), 1)
        task.cancel()
        with self.assertRaises(asyncio.CancelledError):
            await task
        self.assertTrue(stream.closed)
        self.assertEqual(len(self.requests), 1)

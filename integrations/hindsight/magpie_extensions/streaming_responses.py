"""Hindsight 1.4.1 consolidation transport for Magpie's Responses endpoint."""

import asyncio
import os
from contextvars import ContextVar
from typing import Any

from hindsight_api.engine.llm_interface import ProviderContentPolicyError
from hindsight_api.engine.providers.openai_responses_llm import (
    OpenAIResponsesLLM,
    RetryableResponsesError,
)
from hindsight_api.engine.remote_retry import is_transient_remote_error
from openai import APIConnectionError, APIError, APIStatusError

_SCOPE = ContextVar("hindsight_llm_scope", default=None)
_DEDUP_MODEL = os.environ.get("HINDSIGHT_API_CONSOLIDATION_DEDUP_LLM_MODEL", "group/fast-cheap")

_PROGRESS = {
    "response.output_text.delta",
    "response.reasoning_text.delta",
    "response.reasoning_summary_text.delta",
    "response.reasoning.delta",
    "response.reasoning_summary.delta",
}


def _failure(code: str | None) -> Exception:
    # Provider error messages can contain memory text. Keep them out of retry logs.
    if code in ("content_filter", "content_policy_violation"):
        return ProviderContentPolicyError("Responses stream blocked by policy")
    if code in ("server_error", "server_is_overloaded", "rate_limit_exceeded", "timeout"):
        return RetryableResponsesError(f"Transient Responses stream failure ({code})")
    return RuntimeError("Responses stream failed without a retryable code")


def _completed(response: Any, done: dict[int, Any], seen: set[int]) -> Any:
    if not response.output:
        # Some relays omit the terminal output array. Never repair a gap using deltas.
        if not done or seen != set(done) or seen != set(range(len(done))):
            raise RetryableResponsesError("Missing completed output items")
        response.output = [done[i] for i in range(len(done))]
    has_reply = False
    for item in response.output:
        if item.type == "reasoning":
            continue
        if item.type != "message" or item.role != "assistant":
            raise RuntimeError("Unexpected non-message output in consolidation")
        if item.status != "completed":
            raise RetryableResponsesError("Unfinished response message")
        for part in item.content:
            if part.type == "refusal":
                raise ProviderContentPolicyError("Responses stream refused")
            if part.type != "output_text":
                raise RuntimeError("Unexpected response content")
            if getattr(item, "phase", None) != "commentary" and part.text.strip():
                has_reply = True
    if not has_reply:
        raise RetryableResponsesError("Missing final response message")
    return response


class StreamingResponsesLLM(OpenAIResponsesLLM):
    """Use only as HINDSIGHT_API_CONSOLIDATION_LLM_PROVIDER."""

    idle_seconds = 90.0

    async def call(self, *args: Any, **kwargs: Any) -> Any:
        scope = kwargs.get("scope", args[4] if len(args) > 4 else "memory")
        token = _SCOPE.set(scope)
        try:
            return await super().call(*args, **kwargs)
        finally:
            _SCOPE.reset(token)

    async def _create_response(self, params: dict[str, Any]) -> Any:
        model = _DEDUP_MODEL if _SCOPE.get() == "consolidation_dedup" else params["model"]
        body = {**params, "model": model, "stream": True, "store": False}
        if "extra_body" in body:
            body["extra_body"] = {k: v for k, v in body["extra_body"].items() if k not in ("stream", "store")}
        try:
            async with await self._client.responses.create(**body) as stream:
                return await self._consume(stream)
        except (APIConnectionError, APIStatusError):
            raise  # The parent handles HTTP errors, quotas and backoff.
        except APIError as exc:
            failure = _failure(exc.code)
        except Exception as exc:
            if not is_transient_remote_error(exc):
                raise
            failure = RetryableResponsesError("Responses stream interrupted")
        # Hindsight logs __context__ even for `raise ... from None`.
        raise failure

    async def _consume(self, stream: Any) -> Any:
        done = {}
        seen = set()
        # Leave first-content failover to Magpie. The parent's wall clock always runs.
        async with asyncio.timeout(None) as idle:
            async for event in stream:
                kind = event.type
                index = getattr(event, "output_index", None)
                if index is not None:
                    seen.add(index)
                if kind in _PROGRESS and event.delta:
                    idle.reschedule(asyncio.get_running_loop().time() + self.idle_seconds)
                elif kind == "response.output_item.done":
                    if not isinstance(index, int) or index < 0 or index in done:
                        raise RetryableResponsesError("Ambiguous output item index")
                    done[index] = event.item
                    idle.reschedule(asyncio.get_running_loop().time() + self.idle_seconds)
                elif kind in ("response.refusal.delta", "response.refusal.done"):
                    raise ProviderContentPolicyError("Responses stream refused")
                elif kind == "error":
                    raise _failure(event.code)
                elif kind in ("response.completed", "response.incomplete", "response.failed"):
                    response = event.response
                    if kind == "response.failed" or response.error or response.status == "failed":
                        raise _failure(getattr(response.error, "code", None))
                    if response.status == "incomplete":
                        reason = getattr(response.incomplete_details, "reason", None)
                        if reason in ("max_output_tokens", "content_filter"):
                            return response  # Parent records usage and raises the typed error.
                    if (
                        kind != "response.completed"
                        or response.status != "completed"
                        or response.incomplete_details
                    ):
                        raise RuntimeError("Unsuccessful Responses terminal event")
                    return _completed(response, done, seen)
        raise RetryableResponsesError("Responses stream ended without a terminal event")

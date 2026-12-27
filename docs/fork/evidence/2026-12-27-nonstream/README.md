# MAGPIE-1227-RESILIENCE · local verification · 2026-12-27

Base `44418cb5d` includes the [7744 rollout record](../2026-12-26-7744/README.md).
The control session reported 69 cancellations at 150 seconds on the first
of 16 candidates. The tests below used synthetic requests, temporary homes
and loopback servers. This is a local candidate. No deployment took place.

## HTTP contract

A temporary Go test overlay ran `httptest.NewServer(s.Handler())` with an
HTTP client timeout of 150 seconds. It posted to `/v1/chat/completions` for
`group/general` in order with `firstToken: 34` and `nonStreamTimeout: 50`.
The first fake upstream, named `nvidia/inkling-2-small`, read the request
and left the connection open. For streams it sent one SSE comment every
second. The second, `backup/m`, answered immediately. Any request to the
remaining 14 models failed the check.

| Run | Client wall time | First / second / other calls | Outcome |
| --- | ---: | ---: | --- |
| `44418cb5d`, non-streamed | 150.000 s | 1 / 0 / 0 | No HTTP reply. The gateway recorded 499 `agent_canceled` without a rest. |
| Candidate, non-streamed | 50.124 s | 1 / 1 / 0 | First attempt 504 `nonstream_timeout` with a rest and handoff. Client received the second model's 200. |
| Candidate, streamed | 34.016 s | 1 / 1 / 0 | 34 comments, no content. First attempt 504 `slow`. Client received the second stream's 200. |

In both successful runs the first server observed cancellation. No bytes
from that server reached the client. The [50-second setting](../../../reference.md#routing-groups)
left about 100 seconds in this setup. Queueing, request preparation and
later attempts also consume the client's time. A remote vendor may still
charge for work already done.

## Repeatable regression

`TestNonStreamTimeoutFallsBack` scales 150/50 seconds to 3/1. The same test
function against the archived base failed all three cases (no headers,
headers alone, partial JSON every 100 ms). Each reached the client deadline
with 499 and calls 1/0. All three passed in about 1.01 s each on the
candidate with calls 1/1. The test checks headers, body, route, usage,
observers and cancellation of the first upstream.

```sh
go test -tags nogui -race -count=1 -shuffle=on \
  -run '^Test(NonStreamTimeout|GroupFirstToken|HomeCandsWaits|GroupWalkStopsAtItsBudget|AdminAPIGroupNonStreamTimeout|OTelGroupTimeoutMetrics)' \
  ./internal/gateway ./internal/gui ./internal/otlp
```

- Responses, Gemini and Messages clients reached a second Chat upstream.
  A native Messages reply could move only while held. A committed reply
  and a hosted tool request each ran once. A local fake plugin also
  completed once in passthrough mode. Without passthrough its first
  request was canceled and the backup answered.
- With one concurrency slot, the next model on the same key answered.
  Four overlapping timeouts shared one rest. A new session returned to
  the first model after its probe succeeded. An existing session stayed
  with the backup. Three consecutive client cancellations gave three
  499s, no handoff and no new rest.
- An unset timeout, a lone candidate, a direct request, pass-through
  errors and a normally slow answer kept their original route. The last
  candidate could finish past the per-member timeout. Expiring the walk
  instead returned 504 `group_budget`, without the held body, its request
  ID or another attempt.
- The management API preserved members and `firstToken` through edits,
  accepted 0 and 540, and rejected invalid values. The OTLP metric test
  failed with the base exporter and passed with both fixed 504 reasons.
  Raw vendor strings stayed out of the attributes.

## Checks and limits

Linux amd64, Go 1.27.5, offline module cache. The lean build used
`CGO_ENABLED=0 GOEXPERIMENT=nojsonv2`, `-tags nogui,grpcnotrace` and
`-trimpath`. The production Go 1.26 toolchain was not available locally.

- 77 focused Go tests passed with `-race` and 89 in the lean build,
  including 12 JSON compatibility checks. Five cancellation, commitment,
  concurrency and budget tests passed five consecutive runs under `-race`.
  `go vet -tags nogui` passed for gateway, provider, gui, usage, otlp and uilang.
- Applying the code patches to a clean archive of `44418cb5d` gave a
  byte-identical lean binary. That copy passed 1,097 selected Go tests
  with no skips, including routing, passthrough, plugin and JSON cases.
  This run used Bun 1.5.0 from the local cache and included the 17 cases
  skipped in the earlier `-short` run of the routing selection.
- Chromium passed 43 tests across `group-first-token`, `group-defaults`,
  `provider-first-token` and `routing-went-on`. The editor ran at 1100 and
  420 pixels in six languages. The old UI failed the new route explanation
  check. All five Routing dictionaries matched keys and placeholders.
  WebKit could not start because the host lacks `libicudata.so.74`.
- The six-package `-short` run during development exposed two usage-cache
  key changes. Moving the new constants outside the hashed ledger source
  removed both. The usage suite then passed 655 tests with one skip.
  All 23 other failures reproduced on `44418cb5d`. Twelve JSON checks passed
  with `nojsonv2`. The others involved CLI discovery, environment and path
  fixtures, session discovery or WSL loopback. Two language checks also
  reproduced the base's 11 missing Korean keys in the Usage plugin.
  These results cover the selected packages and local simulations only.

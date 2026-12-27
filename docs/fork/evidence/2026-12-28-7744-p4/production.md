# Magpie 0.1.7744-p4 on docker1, 2026-12-28 AEST

The local candidate/0.1.7744-p4 branch was fast-forwarded from 6bb1e0e71
to 9c82aff2dd893af2921e42a6dd6e5fba9735f900. The former records the
deployment of p3 build 062cd2cff. The upstream base remains v0.1.7744.
The Trident main branch advanced from 5a8c2a6 to 8bd52ad.
The unrelated front-end edits, published file and review records retained
their pre-deployment checksums. No production ballots were submitted.

## Validation

- Gateway selection, routes and OTLP passed 598 top-level cases. Six plugin
  cases and two subcases of a seventh test needed a newer Bun on PATH.
  All seven tests including both subcases passed in isolation with a
  checksum-matched copy of the production plugin runtime, Bun 1.5.0.
  The workstation default stayed at 1.4.5. The independent race selection
  passed 61 tests, including TestRequestBudgetSocketUpload.
- Trident passed 461 main tests and all 31 portable tests. All 12 skipped
  main cases passed separately, five via the docker1 sandbox and seven with
  local assets and EvalScope. The local trial needed runs/judge-deps in the
  isolated copy. After deployment 20 audit tests passed against temporary
  files and a separate Unix-only PostgreSQL cluster. The production database
  was outside that test. These test counts overlap.
- Eleven synthetic TLS cases with the real Trident client and the Go gateway
  passed. A 4.571 s negative control timed out on p3 with two waits, a 429
  and a canceled last attempt. P4 served a valid judgment in 2.914 s without
  a hint and 2.441 s with one. The parent rule test initially supplied too
  little text for the rule to match. A matched rule allowed the selected
  child to switch providers. An unmatched rule kept the order and reduced
  the second wait. A separate child boundary also kept the order.
- The deployment entry matched p3 byte for byte. All 86 deployment tests,
  bash syntax and ShellCheck passed. The build used Go 1.26.12 linux/amd64.
  The isolated preflight and production switch used the same image. All
  199 model IDs, 42 providers and 54 groups matched in the preflight snapshot.

## Production cutover

Previous image
`sha256:48c8857e9b8b97c5ebd33ba81923131b71ea3151cf1252e018134e6bfb2e0c61`.
Target image
`sha256:8df2441bace0ef1bccc44b90fa114e7f588210254be0e2dfee23074686b717cc`.
The previous container stopped at 00:07:54 AEST. The new one started
at 00:10:57 AEST, about 184 seconds later, before readiness checks.
The original container and checked archive were kept. The deployment
used --accept-only --no-rollback and exited 0. Real inference returned
HTTP 200. The result was ACCEPTED / acceptance_only at 00:11:32 AEST.
That receipt records zero seconds of built-in observation. The initial
12 upstream 429 attempts belonged to four routes that ultimately returned
200. The local evidence commit is separate from the image build.
No production/stable promotion, remote publication or retry-count change.

## Production Trident client

The deployed Python judge sent one synthetic math comparison to each
permitted group over HTTPS. All three judgments were valid and equivalent
with exact evidence quotes. No leaderboard ingestion or queue was involved.
The clocks remained 85/45/150 seconds. The first-token and non-streaming
limits were 34/50, 60/75 and 34/105 seconds in group order.

| Group | Transport | Client elapsed | Gateway tries |
| --- | --- | ---: | --- |
| general | SSE | 35.265 s | thinkingmachines/inkling-2-small 504 at 34 s, grok-4.7@500k 200 |
| fast-cheap | JSON | 4.634 s | z-ai/glm-5.3-flash 200 with adaptive wait 49.974 s |
| ultra | SSE | 2.049 s | muse-ember-1.1-free 429, deepseek/deepseek-v4.1-flash 200 |

The general budget fell from 149975 to 115973 ms. The ultra budget fell
from 149976 to 149385 ms. These were real handoffs. A same-priority
provider move cannot be inferred merely from a handoff.

## Unbudgeted clients

An independent check copied the running /magpie binary (SHA-256
`aeac5c6b40ed59abf1eb5a83f0465efa36701c2756851a4a4ee36fe5f0ea6655`)
into a private loopback-only namespace with fresh synthetic providers.
Two short-clock cases and two real-clock cases passed. No production
timeout or outage was injected.

- Equal-priority alternatives, one slow provider with two models. The first
  model timed out after 105 s. The providerSwitch flag was set. The next
  provider returned 429. A third provider answered in 38 s, 143.034 s total.
- Separate child groups. The gateway kept the order, waited 105 s then 70 s,
  got 429 and received the 38 s answer in 213.048 s total. Both tests used
  a 240 s simulated caller limit with no client budget header. These times
  do not represent Trident's 150 s limit or real upstream latency.
- A live trace sample at 00:15 AEST showed seven shortened attempts without
  a client hint. The observed waits were 33333, 25000, 20000 and 16666 ms.
  Each belonged to a route ending in HTTP 200. The count is attempts,
  with potentially several per route.

## Independent observation

From 00:11:36 to 00:21:36 AEST all 11 checks recorded the same running
container and image, healthy, zero restarts, no OOM and trusted HTTPS 200.
No protocol errors, fatal entries or 5xx log matches were observed. The
observation was independent of the immediate receipt. At the first read,
103 routes ended in 200 and four in 400. Some attempt rows were still
pending at the sampling cutoff. Rereading the same timestamp window at
00:24:25 AEST after late writes found 104 final 200s and six final 400s.
All three Trident checks ended in 200.

All six 400s were invalid_request_error responses from other clients
using Ling 3.1 Flash (five 1019, one unsuffixed). Matching error text
for each model was present under p3. At least one route hit the 400
after three timeouts. The specific invalid parameter was not established.

# Magpie 0.1.7744-p3 on docker1, 2026-12-27

Built from feat/adaptive-candidates-1227 at
062cd2cffb7a7492ae16e366a06740af8a87be5a on 56dfb9af3.
The upstream base remains v0.1.7744. The previous p2 build at 9a6d901d6
differs from 56dfb9af3 only in documentation. The production image changed
from sha256:5561a5ca9ccffca3b9fb222e63fcd1581eb1331dd9fdaa0db248ed29a1fe8964
to sha256:48c8857e9b8b97c5ebd33ba81923131b71ea3151cf1252e018134e6bfb2e0c61.
The isolated check and the production cutover used the same image.
The build used golang:1.26-alpine (Go 1.26.12 linux/amd64).

## Routing and verification

The optional client budget bounds a request and shares remaining time among
eligible candidates. The Smart slow-peer tie breaker now applies in expiring
and fast groups as well. 581303759 keeps free seats, expiry hours, wallet
ranking, speed bands and probe turns in their existing priority classes.
635cad95d opts in at the gateway on budgeted calls. Other strategies retain
their existing routing. No upstream update or group rewrite was needed.

- Deployment entry unchanged. All 86 tests, bash syntax and ShellCheck passed.
- Trident 5a8c2a6 passed 454 main tests with 12 skipped, all 31 portable
  tests and portable checksums. Go race checks passed 50 top-level tests
  including socket upload timeout. Two gateway cases ran 10 times each
  under the race detector with no failures. These suites overlap.
- The real Python client and Go gateway passed 6 loopback TLS scenarios
  with synthetic data in 8.36 s. They covered ABC-A recovery, streaming,
  non-streaming, same-group downgrade and two timeout-driven reorders.
  After two stalls both expiring and fast selected the second member
  first with cooldowns cleared. Short clocks were used for fault injection.
- Two extra expiring cases ran with a 150 s budget. The streaming case
  passed in 34.13 s and the whole-reply case in 50.12 s. Candidate budgets
  fell from 149994 to 115992 ms and 149993 to 99988 ms respectively.
  Live model latency and savings were outside this comparison.

## Production

The first isolated check misread the disabled-member list as a group switch.
After correcting the check to require an enabled member, TLS, access checks,
binary version and the snapshot passed with 200 models, 42 providers and
54 groups unchanged. Both isolated containers and test volumes were removed.

Unit magpie7744-kIgK69ekdI ran in immediate acceptance mode with no automatic
rollback. The old container and verified stopped-volume archive were retained.
The new binary reported 0.1.7744-p3. A real fast-cheap inference returned 200.
The receipt at 10:29:46 UTC was ACCEPTED, acceptance_only, with zero log 5xx
and protocol errors. The 14 rate-limit attempts in the receipt belonged to
four distinct routes. Each ended with HTTP 200 after 5, 5, 4 and 4 tries.
There was no extended PASSED promotion.

The Trident caller previously allowed only general. After the isolated trial
the model allowlist was expanded to exactly general, fast-cheap and ultra.
The live authenticated model list confirmed all three. Routing remains
expiring, fast and expiring. The general group still has 34 s first-token
and 50 s whole-reply waits. The other groups have no explicit group-level
whole-reply timeout. The budget header alone does not turn one on.
Trident fast-forwarded from 3206d46 to 5a8c2a6 and restarted idle with
85/45/150 s limits. The original frontend edits, leaderboard and six review
files retained their hashes. No historical evaluation was replayed.

## Observation and wider regression

From 10:29:56 to 10:39:56 UTC all 11 samples had the same healthy container
and image, zero restarts, no OOM and trusted HTTPS 200. The old container
stopped at 10:26:10 and p3 started at 10:29:15 UTC. Allow extra time for
health readiness in addition to the 185 seconds between containers.

In a 10:42:04 UTC readback of usage rows timestamped in the observation
window, 106 final responses were HTTP 200 and three were HTTP 400
invalid_request_error. Seventeen attempts handed off to another candidate.
Seven routes recovered within the window. One route had five handoffs
in the window but its final record carried a start time before the window.
Matching by route ID back to startup showed a 499 after seven attempts.
The 12 HTTP 504s, two 502s, one 402 and two 429s in the window were
attempts. There were no final 5xx, protocol errors or fatal log entries
observed. This aggregate traffic cannot establish Trident scoring accuracy.

The single gateway run reached the 10 minute suite deadline while repeating
a Gemini test that passed in its own shard. An offline workspace and 23
shards covered all listed tests, counting each top-level test once. The routes package passed 47 tests. For the gateway,
7745 passed, 276 skipped and one failed out of 8022. The shell fixture in
TestClaudeClientCacheAbsentUnchanged produced actual newlines under
BASHOPTS=xpg_echo. With that option the test failed twice on both p2
and p3. Without it the same test passed twice on each version. No change
was made to the cache handler or fixture. This was a gateway and routing
regression, not a rerun of every package in the repository.

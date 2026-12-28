# 0.1.7906-p1 integration and release review

Pinned upstream v0.1.7906 (61a9d7bcf), production control 0.1.7744-p5
(101be4dfe), candidate 408f26d0a. Go 1.26.12, Bun 1.5.0.
Synthetic loopback in separate offline sandboxes. The four cases below
are single observations with scaled clocks, not production percentiles.

| Scenario | P5 | Upstream | Candidate |
|---|---|---|---|
| Normal | 200, one call | 200, one call | 200, one call |
| Non-stream stall, 1 s limit | 200, two calls, 1.005 s | 200, one call, 2.104 s | 200, two calls, 1.004 s |
| Stream stall | 200, two calls, 1.009 s | 200, two calls, 1.005 s | 200, two calls, 1.004 s |
| Client deadline 400 ms | 504, 403 ms | 200, 2105 ms | 504, 403 ms |

The header was absent at the mock provider in all three builds. The pure
upstream control did not enforce the deadline.

## Registry review

Keep all 22 active IDs. Seven contribution threads remain open. No contribution
has evidence for full retirement. Preserve existing inactive decisions.
Test names and contribution commits are linked in PATCHES.md.

- whole-reply, deadline, first-token retain separate timers, upload accounting,
  commitment and cancellation handling. Combined upstream deferred watcher
  startup with the non-stream guard. Use the production candidate rest method.
- recent-slow, nested-pace, peer-handoff retain priority ties, scoped recovery
  and gentler P5 waits. queued-model-3213 retains model-specific cooldown.
- chat-tool retains tool-only refusal memory and ordinary Chat. Adopt upstream
  Chat-only retry with effort none. Fixed a duplicate fixture response.
- nvidia, parameter-fallback, tool-limit, raccoon-chat and raccoon-schema
  retain their narrow compatibility behavior. Their registered regressions pass.
- reply-diagnostics keeps error evidence while archive-only writers bypass
  diagnostic pages. usage-route keeps retry outcome and dual speed checks.
- route-navigation and wheel-scroll retain targeted navigation and late loading
  behavior. version keeps fork suffix comparison. claude-fixture-3280 and
  fixture-compat keep portable fixtures. docker1 and governance keep audited
  local release controls.

## Validation

Sharded gateway tests (top-level pass / skip / fail) P5 8010/26/0,
upstream 8129/26/2 (Claude shell fixtures), candidate 8185/26/0.
Skips include real browser, live clients and platform-dependent tests.
Both #10412 regressions passed. Initial merge compilation, watcher and tool
failures corrected before the final sharded run. Focused race checks and
Linux/Windows gateway vet passed. Six additional registered Go checks and
100 governance/deployment tests passed. Shell syntax and ShellCheck passed.

Candidate short suite outside gateway passed 169 packages including plugins.
The imgmask package failed two Tesseract subtests (short values and screenshot)
on all three builds, independently reproduced. No imgmask delta from P5.
Separate monolithic short control runs timed out in gateway after 12 minutes.
Both interrupted tests passed in all sharded runs. A P5 artifact failure and
an upstream plugin sweep failure in short runs did not recur in the candidate.
The full repository is not claimed green.

Chromium ledger/navigation/speed serial rerun 22/22 after parallel load
timeouts. Chromium registered UI tests passed (101 including parent cases).
The separate WebKit launch initially lacked a browser. With the cached runtime
32 page checks and all 40 late-wheel cases passed. Unheard wheels passed 39/40.
The 420px Chinese Usage first-open view intermittently went from 89 to 59 px.
Five interleaved runs per build reproduced that exact jump twice in P5,
twice upstream and once in the candidate. Keep this as an open baseline
limitation, not a clean pass. No assertions were relaxed.

Docker1 isolated preflight matched all 193 models and the provider, group
and settings snapshots. Trident access and group clocks (34/50, 60/75,
34/105 seconds) passed. Deployment uses the preflight image by digest.

## Production

Merge ba492c629 has the release commit as its second parent. All 279
upstream commits since v0.1.7744 are reachable from the build, zero missing.
Real inference succeeded and the transaction returned ACCEPTED. Workstation
reboot interrupted the first observation at seven samples. Discarded that
window for promotion and collected eleven fresh HTTPS 200 samples over
602.245432 seconds, same healthy container and image, no restart or OOM.
The deployed source stays pinned to v0.1.7906.

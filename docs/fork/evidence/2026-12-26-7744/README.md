# docker1 · 0.1.7744-p1

Build source `343708b716bc90a311fd2abda8ecd874f9555d75` merges release
`9f6f77c1e` and production record `3afc7f66d`, incorporating the behavior
and tests of `e6b80acf0`. See [the integration ledger](../../../../PATCHES.md)
for decisions. The previous running build was 0.1.7060-p1 (`b13998196bb2`).

## Verification

- Linux CGO-disabled nogui,grpcnotrace build and go vet (gateway/gui/update) passed.
  82 targeted Go tests passed across the three packages. A separate 19-test
  gateway run included identical/distinct reasoning, tool-count fallback and
  tool conflict limits. These counts overlap. No full suite this round.
- Both pristine 7744 and candidate passed TestPolicyRefusalShapes,
  TestLateInvalidPromptKeepsCode (Chat and Anthropic) and TestLastOneSlowDoesNotRest.
- Overlaying only the two Go test files from the Chat repair onto pristine
  7744 reproduced 400s for requested effort, default effort and translated
  traffic. Candidate passed all three, including tools, next-turn routing
  and the limit on retries. Fixtures stand in for external OpenAI calls.
- Chromium 54/54. WebKit 51/54 with the previous private Playwright runtime
  after missing ICU in the default environment. Both languages and the parent
  suite report the same list scroll restoration error on pristine 7744 and
  candidate (179 vs 210). Delayed wheel, canceled chain and proxy mount pass.
- Bash syntax, ShellCheck and all 86 deployment tests passed. New case first
  reproduced unwanted rollback, then verified failed inference leaves the
  candidate named magpie, old container stopped, backup intact and runtime.env
  removed. Default rollback tests still pass.
- Upstream scan on Dec 26 included [#2670](https://github.com/yetone/magpie/issues/2670),
  [#11334](https://github.com/yetone/magpie/issues/11334) and
  [PR #1351](https://github.com/yetone/magpie/pull/1351). Maintainer-only PRs,
  read-only upstream permissions. No PR, Docker Hub or Git push.
- First docker1 build used cached Go 1.26.10 and stopped before switching.
  Refreshed golang:1.26-alpine to Go 1.26.12, as required by go.mod.

## Production

- Isolated docker1 smoke compared 219 models, 41 providers and 54 groups.
  No snapshot delta. Removed the smoke container and its private volume.
- Image sha256:b0942b7521a8e09830157c9180548fd51c3c89a9138501919f4cb6b628dd1a89.
  Reviewed entry SHA-256 798375e1a555f67d14524c16843122cd91be5b36c629ac25da8ba8f7ba9880ac.
  Unit magpie7744-6X8YHpxk1z used `--accept-only --no-rollback`.
  On failure notify the owner first, preserve evidence and deploy a tested
  forward fix under a fresh version.
- UTC 09:41:52 old container abdb612b29da stopped, retained with verified
  archive /var/lib/magpie-deploy/0.1.7744-p1/volume.tgz. New container
  2cfd435488a9 started at 09:44:58. Binary 0.1.7744-p1, acceptance diff {}.
  09:46:11 real Chat Completions inference returned 200 with content.
  result.json recorded ACCEPTED (acceptance_only, observation_seconds=0).
- Receipt counted 10 HTTP 200 and 7 HTTP 429 attempts, no 5xx or protocol
  errors. All seven marked handed_on. Six were OpenCode Zen free quota
  errors and one CommandCode rate limit. Notified owner. No rollback.

## Separate health observation

09:46:34–09:56:34 UTC, 600 seconds. All 11 one-minute samples matched
the same container and image, running and healthy, zero restarts, no OOM,
HTTPS /magpie-ca.crt 200 with verified TLS. No panic, fatal or protocol_error
matches in container logs. This does not change the receipt to PASSED.

At cutoff, usage since startup had 224 attempt records (205 × 200, 1 × 402,
9 × 429, 4 × 499, 1 × 503, 4 × 504). Of 11 route IDs with errors, 7 ended
in 200 and 4 in agent_canceled (499), including a roughly 240-second wait.
NVIDIA timeouts and provider quota limits warrant follow-up if repeated.
No terminal 5xx observed. No confirmed regression requiring a forward build.

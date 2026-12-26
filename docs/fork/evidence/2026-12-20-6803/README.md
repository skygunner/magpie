# Magpie 0.1.6803-p1 integration and production switch (2026-12-20)

- Upstream base: `v0.1.6803` at `ccdca4f8e` (331 upstream commits after `v0.1.6631`)
- Previous production: `0.1.6631-p2`, image `sha256:93154fc4f31d...`, container `24b396b4...`
- Candidate branch: `candidate/0.1.6803-p1`; build source commit `d0e8d084a` (merge commit `f8ce1108c`)
- Built image: `magpie:0.1.6803-p1`, `sha256:8393ba956bcf9f51daea8ae9dc7fcbced46cb42478f181ec8de5f5b95d73832f`
- New production container: `1086436e09e50e4990eac06a1b1376e01b92aa2b14aca08dbe35d3d60b95f9f9`
- Deploy receipt: `ACCEPTED` (`acceptance_only`), `2026-12-19T18:42:45Z`; container healthy, restarts 0

## Patch decisions against v0.1.6803

- **#10412 absorbed, removed.** Upstream `1fb7b5db4` preserves the flagged
  `invalid_prompt` code when the streamed message carries the policy-refusal
  words and owns `TestLateInvalidPromptKeepsCode`. The fork's duplicate comment
  and docs bullet were dropped.
- **Retained:** #3035 (guided grammar downgrade), #3635 (NVIDIA reasoning
  parameter compatibility), #3636 (named parameter-list failover), #3794
  (tool-count failover), #3623 (Usage attempt history, narrowed refresh),
  #3624 (Usage → Routing reveal), #3948 (protocol diagnostics), #4385
  (interrupted pixel-wheel restore), #7668 (Raccoon SenseNova reasoning
  dedupe), #8028 (Raccoon GLM JSON-schema group skip), slow first token
  ladder, build `-pN` version handling, and the 6631-p2 deployment tooling.
- **Remain suspended/absent:** #3487 remainder, #3788, #3791, cooldown
  settings; absorbed #3417, #7864, #7867 remain out.
- Merge conflicts resolved upstream-first in `docs/subsystems/gateway-routing.md`,
  `docs/subsystems/gui-shell.md`, `internal/gateway/prev_response.go` (kept
  upstream `newReplyEvents`, attached to `captureResponseWriter` with fork
  status/header tracking), and `internal/gateway/responses.go` (upstream #10412).

## Verification

- `go build -tags nogui,grpcnotrace` passed; `go vet` on gateway/gui/update passed.
- Focused gateway regressions: 59 tests passed (late invalid prompt, policy
  refusal shapes, Raccoon schema, NVIDIA parameters, protocol diagnostics,
  parameter-list and tool-count failover, slow-start ladder, format refusal).
- `internal/update` and GUI budget tests: 6 passed.
- `scripts/test_deploy_docker1.py`: 85 tests passed.
- Full `go test -short -tags nogui ./...` with Go 1.27.5: failures observed in
  `internal/agent`, `internal/cli`, and `internal/gateway` reproduce on clean
  `v0.1.6803` (13 failing tests in the full run: 7 agent/cli + 6 gateway
  toolchain/environment cases; gateway alone also hit the 20-minute host
  timeout at `TestSlowUplinkSkipsTheLostTry`). The gateway test and
  `TestOverloadedPoolNotHammered` pass focused on both trees; no merge-specific
  failure found.
- Playwright Chromium targeted tests passed: `click-scroll` (12), `view-open-wheel`
  (20), `routing-deciding` (20, including each-route-once), `usage-ledger-detail`
  (5), `usage-routing-visible` (5). WebKit could not launch on this host because
  system `libicudata.so.74` and related WebKit libraries are absent; those launches
  fail before any assertion. This is an environment limitation, not an assertion failure.

## Isolated smoke (before switch)

- Baseline production: 234 models, 39 providers, 53 groups
- Candidate 0.1.6803-p1: 231 models, 39 providers, 52 groups
- Delta recorded, not blocking: removed group `auto-kimi-k3`; removed models
  `auto/kimi-k3`, `volcengine/deepseek-v4.1-flash`, `volcengine/kimi-k3`.
  See `smoke.log`, and `acceptance-diff.json` from the transaction.

## Post-switch small-scope tests (no rollback)

- TLS `/magpie-ca.crt`: HTTP 200 (5 ms)
- `/v1/models` with production key: HTTP 200, 216 models visible, includes `group/fast-cheap`
- Chat non-stream `group/fast-cheap`: HTTP 200, non-empty content
- Chat stream: HTTP 200, 34 chunks, non-empty content
- Responses non-stream: HTTP 200, status `completed`, non-empty output
- Anthropic Messages non-stream: HTTP 200, non-empty content
- Container health `healthy`, restarts `0`; recent container logs contain no
  panic/fatal/5xx/protocol-error lines.
- Transaction acceptance counts: `200: 3`, `429: 3`, `log_5xx: 0`,
  `protocol_error: 0`.

Artifacts: `deployment-result.json`, `acceptance-diff.json`, `smoke.log`,
`postcheck.py`, `postcheck-output.txt`.
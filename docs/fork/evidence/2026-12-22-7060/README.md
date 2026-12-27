# Magpie 0.1.7060-p1 integration and production switch (2026-12-22)

- Upstream base: `v0.1.7060` at `8537d4985` (439 upstream commits after `v0.1.6803`)
- Previous production: `0.1.6803-p1`, image `sha256:8393ba956bcf...`, container `1086436e09e5...`
- Candidate branch: `candidate/0.1.7060-p1`; build source commit `d89ccab41` (merge of `e86b542a1` into `v0.1.7060`)
- Built image: `magpie:0.1.7060-p1`, `sha256:b13998196bb214abc561d4e4e57fd9ae47ce89033b3156dc688fb831ea7a3192`
- New production container: `abdb612b29da2e78f40862dd12fbb3a9b8e5133abafbca052c2f40abae4d2a70`
- Deploy receipt: `ACCEPTED` (`acceptance_only`), `2026-12-22T16:33:51Z`; container healthy, restarts 0
- Old container retained as `magpie-pre-0.1.7060-p1-83377188440b...`; volume backup `volume.tgz` (~1.6GB) on docker1.

## Patch decisions against v0.1.7060

- **#3035 suspended this round (new semantic conflict).** Upstream `0e78cae4c`
  (#10991) reworked `refusesFormat` to `(400||422) && formatRefusal &&
  formatUnsupported && !formatSchemaInvalid`, where `formatSchemaInvalid`
  explicitly matches `grammar`. The fork's `guided_grammar|compile_grammar`
  addition to `formatRefusal` (SenseNova guided-decoding downgrade to
  json_object) is therefore neutralized by upstream's new policy, and the fork
  tests `TestGrammarFormatRefusalStatus` / `TestPassthroughSchemaRefusedAsGrammarErrorAskedAsObject`
  (grammar → capability refusal) directly contradict upstream
  `TestRefusesFormatDistinguishesCapabilityFromSchemaError` (grammar → not a
  capability refusal). Per the standing upstream-first policy (competing
  semantics are suspended, not forced together), the fork regex increment and
  its two tests were removed; `format.go` and `format_refused_test.go` taken
  from upstream. **Behavior change:** SenseNova grammar compile errors now
  return the 400 to the client instead of downgrading to json_object, which may
  affect Codex title/description requests routed to SenseNova. Suspension does
  not mean upstream implements the former fork guarantee.
- **Retained:** #3635 (NVIDIA named optional fields + reasoning alias sync),
  #3636/#3794 (named parameter-list and tool-count failover), #3623 (Usage
  attempt history, narrowed canceled/499 refresh), #3624 (Usage → Routing
  reveal), #3948 (bounded protocol diagnostics + committed HTTP status),
  #4385 (interrupted pixel-wheel restore), #7668 (Raccoon SenseNova reasoning
  dedupe), #8028 (Raccoon GLM JSON-schema group skip), slow-first-token rest
  ladder, build `-pN` version handling, and the deployment tooling.
- **Remain suspended/absent:** #3487 remainder, #3788, #3791, cooldown settings;
  absorbed #3417, #7864, #7867, #10412 remain out. plugins PR #366 (Cloudflare
  Workers AI 0.0.5) kept separately.

## Merge conflicts resolved (upstream-first)

1. `internal/gateway/fallback.go` (`shapeRefused`): kept both fork
   `refusedParameterList(raw)` and upstream `provider.StreamRequired(body)`.
2. `internal/gateway/format.go` + `format_refused_test.go`: #3035 suspended,
   upstream #10991 adopted (see above).
3. `internal/gateway/chat_tool_reasoning_test.go`: kept upstream
   `TestChatReplayReasoningProviderFlag`/`replayUpstream` and fork
   `TestRaccoonReasoningRelay`/`TestDistinctReasoningKept`.
4. `docs/subsystems/gui-shell.md`: took upstream's new Gateway chat-page bullet,
   appended the fork Usage/Request-outcome/Suspended-cooldown sections.
5. `internal/gateway/prev_response.go` (#3948): adapted to upstream's reworked
   `prev_response.go`; fork `captureResponseWriter` carries status/header and
   `events` directly; removed `conversationWriter` (conversations.go,
   gateway_hooks.go) without restoring the old wrapper.

## Verification

- `go build -tags nogui,grpcnotrace` passed; `go vet` on gateway/gui/update passed.
- Deployment gate: `TestLateInvalidPromptKeepsCode` (anthropic + chat) and
  `TestPolicyRefusalShapes` pass on the candidate; upstream #10991
  `TestRefusesFormatDistinguishesCapabilityFromSchemaError` and
  `TestPerRequestInvalidSchemaDoesNotPoisonSchemaRefused` pass.
- Focused gateway regressions: 19+ top-level tests passed (NVIDIA, OpenAI
  reasoning sampling, slow-start ladder, parameter-list/tool-count failover,
  format refusal, protocol, reasoning carry, Raccoon schema/reasoning relay).
- `internal/update` + GUI budget tests: 6 passed.
- `scripts/test_deploy_docker1.py`: 85 tests passed.
- Full `go test -short -tags nogui ./...` (Go 1.27.5): every failing test
  reproduces on clean `v0.1.7060` baseline — gateway 7 (JSON control-char
  serialization, Claude Code tap/environment), redact 1, agent 4, cli 3,
  imgmask 2, provider 2, library 5, plugin 34 (NPM fake-registry/WSL/screenshot
  environment). The gui `TestKiroCrewSessionAPI`/`TestSessionReadsRoutes` and
  plugin `TestSearchMagpieAsksAgainAfterAPageFailed` fail only in the full
  parallel run and pass isolated on BOTH candidate and baseline (test-ordering
  pollution; the gui pair also fails on the baseline full gui package). The
  gateway package hit the host 12m timeout; its focused tests pass on candidate
  and baseline. **No merge-introduced regression.**
- UI targeted (Chromium): click-scroll, view-open-wheel, routing-deciding,
  usage-ledger-detail, usage-routing-visible — 30 passed, 0 failed. WebKit not
  verified: `libicudata.so.74` missing on host (launch failure, environment
  limitation, same as the 6803 round).
- Isolated smoke (`smoke.py`): baseline vs candidate 213 models / 40 providers /
  53 groups, cooldown null, **delta NONE**; smoke version `0.1.7060-p1`.

## Deployment and post-switch tests

- `deploy-docker1.sh --accept-only` via `systemd-run` (unit `magpie7060-pVRgrN`):
  `REAL_INFERENCE` status 200 → `ACCEPTANCE_COMPLETE_COMMITTING_RESULT`;
  `ACCEPTED`, usage_counts {200:1}, log_5xx 0, protocol_error 0,
  baseline_5xx_ratio 0.0129, acceptance-diff `{}`.
- Post-switch small-scope real inference (`postcheck.py`, group/fast-cheap):
  tls_ca 200; models 200 (213, has fast-cheap); chat_nonstream 200; chat_stream
  200 (42 chunks); responses_nonstream 200 (completed); anthropic_nonstream 200.
  All non-empty; SUMMARY ok, no failures.
- Container log scan since deploy: no panic/fatal/oom/protocol error/corrupt/5xx;
  healthy, restarts 0.
- Per owner instruction, post-switch findings are reported without rolling back
  the deployed container. `--accept-only` ACCEPTED keeps the candidate branch and
  docs only; no `deployed/` tag, no Docker Hub push, no `git push` (separate
  authorization required).
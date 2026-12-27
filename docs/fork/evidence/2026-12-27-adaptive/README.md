# MAGPIE-1227-ADAPTIVE · local verification · 2026-12-27

Base `56dfb9af3`, including the [7744-p2 whole-reply timeout](../2026-12-27-nonstream/README.md).
Go 1.26.12, offline dependencies, disposable homes, fake clocks and
loopback HTTP only. The client simulated the timeout contract. No real
agent, evaluator, provider account or production service took part.

## Regression checks

- On the base, `TestRequestBudgetHeader` found the header downstream and
  `TestRequestBudgetStopsHeldReply` saw an empty HTTP 200 with a 499 record.
  With only the new request deadline, `TestAdaptiveCandidateHandoff` spent
  all 2.6 seconds on the first member in both modes.
- The translated cut stream and stored refusal each sent two requests
  before the retry guards. Each now sends one. A canceled generation
  and a vendor's 499 leave the preference and cooldown alone.
- After two configured misses with rests cleared, Smart still chose the
  same member before the tie break. Tests now cover recovery, expiry,
  model isolation, quota and wallet order, explicit routing and affinity.
- With `-race`, a socket under a 60 ms request deadline could return
  408 before the context callback ran. Twelve consecutive runs after
  the fix distinguished a budget's 504 from an idle upload's 408.

Run from the repository root in an isolated test environment with
`GOTOOLCHAIN=go1.26.12`, a temporary `HOME` and pinned Go caches.

```sh
go test -tags nogui -mod=readonly -buildvcs=false -count=1 -race \
  -run '^(TestRequestBudget|TestAdaptiveCandidate|TestSmart|TestNonStreamTimeout|TestFirstToken|TestOTelGroupTimeout|TestRequestBodySocketTimeout)' \
  ./internal/gateway ./internal/routes ./internal/otlp
```

## Full checks

- Formatting and diff checks passed. Vet and builds passed on Linux with
  and without `nogui` and for Windows amd64. Wails reported deprecated
  GDK calls during the default Linux vet. Windows was cross-compiled only.
- The broader race selection passed across gateway, routes, usage and
  OTLP. All 129 matching top-level tests passed in the full run. A second
  selection of 20 passed three times with `-race -shuffle=1227`.
- The first `go test -tags nogui ./...` under a temporary home ran 193
  packages. It had 53 top-level failures, including assumptions about
  installed tools, file modes and the source and temporary paths.
- The isolated repeat ran the same 24,755 top-level tests, using the CI
  sharding script for all 8,025 gateway tests. 23,974 passed, 778 skipped
  and 3 failed. Of 193 packages, 161 passed, 30 had no tests and 2 failed.
  The isolated environment had loopback only and no system Node on PATH.
  All 22 extra skips passed in the first run.

All three failures reproduced with the original Go sources overlaid from
`56dfb9af3` in the same environment. The local Tesseract reader missed
placeholder text on synthetic images in `TestMaskShortValueRealReaders`
and `TestMaskRealScreenshot`. Two existing gateway fixtures expect opposite
behavior from shell `echo`. With Bash `xpg_echo` the failing test was
`TestClaudeClientCacheAbsentUnchanged`. With the default Bash setting
that test passed and `TestClaudeCodeEnvironmentInAUserTurnIsTheCallers`
failed, on both revisions. These fixtures are unchanged. The full run
exited with status 1.

## Joint check

Keep a single 150-second logical deadline. At each send, the synthetic
caller sets one `X-Magpie-Timeout-Ms` to the remaining whole milliseconds.
Verify the receiver's [deadline and routing records](../../../subsystems/gateway-routing.md#client-request-budget).
A new HTTP call after 20 seconds has at most 130000 ms. An exhausted
caller sends nothing. No upstream receives the hint.

Use a temporary ordered group with 16 synthetic models. Stall the first
members after incomplete JSON or an SSE comment and role. Complete the
next one immediately. Check for a single clean 200 with only the answering
member's body and headers. Verify the canceled upstream count, decreasing
time in the trace, and that no later model was asked. Repeat without the
header against the [p2 regressions](../../../../internal/gateway/nonstream_timeout_test.go).

The local HTTP overlay measured these four independent calls. The hint
was 149999 ms at dispatch in each case. All four received HTTP 200 before
the original 150-second deadline. Each stalled connection was canceled.

| Reply | First-token / whole limit (s) | Stalled member waits (ms) | Remaining at success dispatch (ms) | Client elapsed (ms) |
| --- | --- | --- | ---: | ---: |
| Whole | 90 / 90 | 49998, 33330 | 66658 | 83361 |
| Stream | 90 / 90 | 49998, 33332 | 66662 | 83337 |
| Whole | 34 / 50 | 50000 | 99996 | 50003 |
| Stream | 34 / 50 | 34000 | 115996 | 34003 |

The shared waits ended with `candidate_budget` and no rest. The p2
settings kept `nonstream_timeout` and `slow` with a rest. No discarded
bytes or vendor request ID reached the caller. Timings are loopback
measurements. They give no guarantee about vendor latency or billing.

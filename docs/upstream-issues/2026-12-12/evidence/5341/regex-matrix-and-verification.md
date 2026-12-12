# #5341 — Bella-rab reset-wording proposal: verification and reply (2026-12-12)

## New activity
- Bella-rab commented (comment 7614705782, 2026-12-11T08:32:06Z): declines a competing refusal fix (credits skygunner's branch), claims the Windows **reset** sibling is uncovered, and offers branch [`fix/windows-stale-lock-refusal-words`](https://github.com/Bella-rab/magpie/tree/fix/windows-stale-lock-refusal-words) at `0aafa72` ("if it is wanted"), with two options: (1) add `WSAECONNRESET` beside our `connectex` alternative, or (2) route `passing` and `RemoteUnreach` through one helper like `internal/netproxy/why.go`'s `refused()`.

## Verification performed (isolated Go env: GOTOOLCHAIN=go1.26.8, scratch HOME/caches, Linux)
1. Regex sources extracted byte-exact:
   - upstream main `99be47a5f` `internal/provider/quota_last.go:58` (no refusal words, has `connection (refused|reset)` and `ECONN[A-Z]+`);
   - our `fix/5341-connectex-keeps-last-quota` head `322292aeb` (adds `connectex:.*actively refused it`);
   - Bella-rab head `f9ab5fb09`/`0aafa72` (adds `actively refused|connectex|WSAECONNREFUSED|WSAECONNRESET`).
2. Matrix (Go RE2, case-insensitive):

   | error text | upstream | fix/5341 | Bella-rab 0aafa72 |
   | --- | --- | --- | --- |
   | `connect: connection refused` | pass | pass | pass |
   | `connectex: … actively refused it` | fail | pass | pass |
   | `wsarecv: … (WSAECONNRESET)` | pass (via `ECONN[A-Z]+`) | pass | pass |
   | `wsarecv: An existing connection was forcibly closed by the remote host.` (bare, no code) | fail | fail | fail |
   | `read: connection reset by peer` | pass | pass | pass |

3. Their red/green claim reproduces:
   - `TestAgyReasonsPass` on their head: green (`ok github.com/yetone/magpie/internal/provider`).
   - Same test with only the `quota_last.go` regex hunk ablated (new tests kept): **red** — reported failure is the connectex case, exactly as they quoted.
   - `TestCodexUsageSaysWhy` incl. `/network` on their head: green.
4. Conclusions:
   - Their red/green is honest, but the reset gap is narrower than stated: WSAE-coded resets already pass everywhere via `ECONN[A-Z]+`; the genuinely uncovered wording is the **bare** wsarecv sentence, which neither branch covers (`forcibly closed` is in no regex).
   - On the regex route the missing alternative would be `forcibly closed` (or `wsarecv`), not `WSAECONNRESET`.
   - Their branch also touches `internal/gateway/remote_reach_test.go` / `internal/gui/remote_unreached_test.go` via `provider.RemoteUnreach` classification, citing separate upstream issues #9781/#9756 — outside this issue's scope.
5. Decision: record + reply; no change to our delivered branch (community branch remains the reset-extension reference, matching the #3655/#2878 precedent). Shared-helper unification is upstream's call.

## Reply
- Posted in English (issue opener yetone, English): comment 7642040567, 2026-12-12T02:10:03Z, https://github.com/yetone/magpie/issues/5341#issuecomment-7642040567
- Author verified skygunner (ID 84759); body byte-identical to `reply-body.txt`; SHA-256 `65e2952b35b65efa0f90cb68988d3d530397648b2289878344dfbd7d0ae93db0` (readback: `readback.json`).

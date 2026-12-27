# Archived before governance migration · 2026-12-28

Historical decisions only. [Current policy](../README.md) and [current registry](../../../PATCHES.md) supersede release instructions below.

# Integration and production — upstream first

User-approved policy (2026-11-05): remove an absorbed patch. Also suspend a
fork patch whose logic overlaps or conflicts with current upstream rules;
do not force both semantics into a conflict resolution. Suspension does not
mean upstream implements every former fork guarantee.

- `main` mirrors upstream. `integration/nightly` is the persistent integration
  branch, merging a pinned release tag per round. Source `fix/*` and `feature/*`
  branches stay available; do not re-pick unchanged patches every round.
- The existing `prod` branch has historical failed candidates in its ancestry.
  It is not evidence of production success. `production/stable` points only
  to successfully observed production source. `candidate/<version>` records a
  tested candidate; `deployed/<version>` is created only after acceptance and
  observation pass. Old `prod/*` tags retain their historical meaning.
- Latest [0.1.7744-p4 rollout](../../../docs/fork/evidence/2026-12-28-7744-p4/production.md)
  (image `8df2441bace0`, build `9c82aff2d`) received ACCEPTED. The independent
  ten-minute health check passed. Retain the same-priority handoff and
  shortened waits on v0.1.7744. Reassess both against native routing at
  the next upstream update. No integration conflict on this base.
- The [0.1.7744-p3 rollout](../../../docs/fork/evidence/2026-12-27-7744-p3/production.md)
  (image `48c8857e9b8b`) received ACCEPTED. Separate 10-minute health
  observation passed. The [p2 rollout](../../../docs/fork/evidence/2026-12-27-nonstream/production.md)
  records the prior deployment. Check the live binary and receipt before each upgrade.

## MAGPIE-ROBUSTNESS-P4 · local routing candidate · 2026-12-27

Base `6bb1e0e71` includes acceptance records for p3 build `062cd2cff`.
Keep p3's optional deadline. Add [same-priority provider handoff](../../../docs/subsystems/gateway-routing.md#handoff-after-a-missed-member-clock)
and reduce enabled waits after misses for callers without a hint.
Scope nested slow points to the group path and exclude shortened waits.
Recheck these local policies against native routing at the next upgrade.
No settings change, new retry or upstream submission. See the p4 rollout above.

## 0.1.7744-p3 · budgeted routing · 2026-12-27

Built on the p2 fork with MAGPIE-1227-ADAPTIVE. Extend the [slow-peer
tie breaker](../../../docs/subsystems/gateway-routing.md#routing-ties-on-budgeted-calls)
to expiring and fast groups. Keep free quota, expiry, wallet order, speed
bands and probe turns. Retain this patch on v0.1.7744. No group settings
or upstream changes. The Trident caller now allows general, fast-cheap
and ultra. Recheck native budget and peer ranking support on the next
upstream update, including whether the optional header is worth proposing.
No pending integration conflict on this base.

## MAGPIE-1227-ADAPTIVE · local candidate on 0.1.7744-p2 · 2026-12-27

Base `56dfb9af3` retains p2's independent whole-reply clock. An optional
[client budget](../../../docs/reference.md#routing-groups) can shorten enabled
member waits and the request as a whole. A short share expiring hands
over a replayable, uncommitted request without a cooldown. On budgeted
calls only, Smart can break an otherwise equal choice on repeated slow
answers. Keep #3791 suspended. Cancellation and an isolated 499 do not
teach the preference.

See the [routing contract](../../../docs/subsystems/gateway-routing.md#client-request-budget)
and [local checks](../../../docs/fork/evidence/2026-12-27-adaptive/README.md).
No upstream integration, submission, deployment or settings change.

## MAGPIE-1227-RESILIENCE · 0.1.7744-p2 · 2026-12-27

Base `44418cb5d` includes the 7744 rollout evidence. The control session
reported 69 non-streaming `group/general` calls canceled at 150 seconds,
all still on the first of 16 candidates. `firstToken: 34` applies to
streams. See the p2 deployment record above.

Reopen the non-streaming failure from #3788 narrowly. The historical
`1e6ad64ed` shared the first-token wait and stopped timing on partial
content. Keep the existing cancellation and model-rest machinery, with
a separate opt-in deadline through completion. Keep #3791 suspended.
Ordinary 499s neither rest the model nor cause a replay. A new upstream
proposal could cover this independent group field and its local stall
tests. No external submission or upstream review was performed this round.

For a 150-second client start at `nonStreamTimeout: 50`, leaving the
stream setting unchanged. [Management and reset](../../../docs/reference.md#routing-groups)
and [local regression evidence](../../../docs/fork/evidence/2026-12-27-nonstream/README.md).

## v0.1.7744-p1 integration ledger · 2026-12-26

Base `9f6f77c1e` (+1,174 commits). Prior build `d89ccab41`, record
`3afc7f66d`. The retained/suspended table below is cumulative. Rechecked
against the target tag and the issue/PR scan. No unresolved policy conflict.

| Area | Decision and evidence | Convergence |
|---|---|---|
| Hermes/OpenCode Chat tools + reasoning | Add `e6b80acf0` from fix/chat-tools-reasoning-responses. On the specific requested/default effort conflict 400 only, use Responses for this turn if usable. Preserve tools and effort, prevent bouncing back. Update #7668's passthrough test for Call. | Highest priority minimal reproduction. [#2670](https://github.com/yetone/magpie/issues/2670) concerns Chat-only endpoints, which cannot take this path. Retire when both TestChatToolConflict tests pass upstream. |
| #3635 / #3636 / #3794 | Keep equivalent NVIDIA aliases, explicit unsupported lists and tool-count fallback. Merge with upstream OpenRouter invalid Messages matching. | Separate narrow vendor examples for upstream. No broad 400 fallback. |
| #7668 / #8028 | Keep Raccoon identical reasoning alias removal and schema-incompatible member skip using upstream size-aware planGroupFor. | Prefer plugin capability support once available. #11334 concerns auth, not these payloads. |
| #3623 / #3624 / #3948 | Keep ordered attempts, canceled refresh, reveal on navigation and bounded diagnostic checks. Keep upstream translations and speed wording. | PR #1351 addresses Context navigation. Recheck historical Usage trace reveal separately. Offer small UI cases separately. |
| #4385 | Keep pixel-step restore pending verified upstream parity. | Remove fork header-centre workaround. Upstream now handles ResizeObserver noise. WebKit scroll restoration fails identically on both builds (179 vs 210). |
| SOCKS test | Drop fork plugin_socks_test.go delta. | Upstream checks both Bun CONNECT forms more precisely. |
| Slow first token | Keep first miss and capped doubling. Upstream still waits for two. Keep warm-up in retry test. | Local policy until upstream settings cover it. |
| #3035 / #3487 / #3788 / #3791 / cooldown editor | Keep suspended. No competing grammar downgrade, accounting, budget or cancellation rules. | #10991 distinction remains authoritative. Reopen only with new evidence. |
| #3417 / #7864 / #7867 / #10412 | Remain upstream-owned. | Recheck behavior at each tag. |
| -pN / deployment | Local only. Add opt-in --no-rollback with explicit failure receipt. | Keep packaging, private runbooks and host scripts out of upstream changes. |

Upstream [contribution policy](https://github.com/yetone/magpie/blob/v0.1.7744/README.md)
restricts PR creation to maintainers. Prepare small sanitized reproducers for
maintainers via their recommended channel if authorized. No external submission.
The scan covered 12 issue lookups, 1,076 updated issue/PR entries since Dec 21,
100 recent PRs and a targeted conflict-text search. Open status alone does not
prove a gap. Refresh both tracker and code checks every round.

## Changes in v0.1.7060-p1 (candidate)

Pinned v0.1.7060 at `8537d4985`, 439 upstream commits after v0.1.6803. The
integration merges `candidate/0.1.6803-p1` (`e86b542a1`) with the production
patch set carried from the prior round. Build source commit `d89ccab41`.

- **#3035 — suspended this round (new semantic conflict).** Upstream `0e78cae4c`
  (#10991) reworked `refusesFormat` to require `formatUnsupported` and exclude
  `formatSchemaInvalid` (which matches `grammar`). The fork's
  `guided_grammar|compile_grammar` addition to `formatRefusal` (SenseNova
  guided-decoding downgrade to json_object) is neutralized by that policy, and
  the fork's grammar tests contradict upstream
  `TestRefusesFormatDistinguishesCapabilityFromSchemaError`. Per the upstream-first
  policy the fork regex increment and its two tests were removed; `format.go`
  and `format_refused_test.go` taken from upstream. Behavior change: SenseNova
  grammar compile errors now return the 400 to the client rather than downgrading
  to json_object (may affect Codex title/description requests routed to SenseNova).
  Suspension does not mean upstream implements the former fork guarantee.
- **#3635, #3636, #3794, #3623, #3624, #3948, #4385, #7668, #8028, slow first
  token, build -pN — retained.** Upstream 0.1.7060 still lacks each behavior;
  focused regressions pass. #3948 adapted to upstream's reworked
  `prev_response.go` (fork `captureResponseWriter` carries status/header and
  `events`; `conversationWriter` removed).
- Prior suspensions (#3487 remainder, #3788, #3791, cooldown settings) and
  absorbed entries (#3417, #7864, #7867, #10412) remain unchanged.
- Four textual conflicts resolved upstream-first: `fallback.go` (`shapeRefused`
  keeps both fork `refusedParameterList` and upstream `provider.StreamRequired`),
  `format_refused_test.go` (#3035 suspended, upstream #10991 adopted),
  `chat_tool_reasoning_test.go` (both upstream and fork reasoning tests kept),
  `docs/subsystems/gui-shell.md` (upstream bullet + fork sections).
- **Verification.** Build/vet pass; deployment gate `TestLateInvalidPromptKeepsCode`
  (anthropic+chat) and `TestPolicyRefusalShapes` pass; upstream #10991 tests pass;
  19+ focused gateway regressions, 6 update/GUI budget tests, 85 deploy-script
  tests pass. Full short-test failures all reproduce on clean v0.1.7060 (baseline
  noise / test-ordering pollution); no merge-introduced regression. UI Chromium
  30 pass / 0 fail; WebKit not verified (host `libicudata.so.74` missing).
- **Deployment.** `--accept-only`; isolated smoke matched 213 models / 40
  providers / 53 groups (delta NONE). Switch finished `ACCEPTED` (200:1, 0 5xx,
  0 protocol errors, healthy, 0 restarts, acceptance-diff `{}`). Post-switch
  Chat/Responses/Anthropic small-scope tests all HTTP 200, non-empty. Evidence in
  [2026-12-22-7060](../../../docs/fork/evidence/2026-12-22-7060/README.md).

## Changes in v0.1.6803-p1 (candidate)

Pinned v0.1.6803 at `ccdca4f8e`, 331 upstream commits after v0.1.6631.
The integration merges `candidate/0.1.6631-p2` (`2670bfe84`) with the
production patch set carried from the prior round. Four textual conflicts
resolved upstream-first:

- **#10412 — absorbed, removed.** Upstream `1fb7b5db4` ("hosted codex=as-sent,
  invalid_prompt code, and incomplete custom tool drops") now preserves the
  flagged `invalid_prompt` code when the streamed message carries the
  policy-refusal words and adds `TestLateInvalidPromptKeepsCode`. The fork's
  duplicate comment and documentation bullet are dropped. Deployment gate
  tests `TestLateInvalidPromptKeepsCode` and `TestPolicyRefusalShapes` pass on
  tag v0.1.6803 and on this candidate.
- **#4385 — retained.** Upstream `app.js` still has the older wheel
  put-back/give-back logic without grouping erased steps per view or
  restoring the full interrupted pixel-step from its origin. Keep
  `forkPixelWheelBudget` and the complete-step restore.
- **#3623, #3624 — retained.** Usage details still show recorded attempt
  history and keep the narrowed refresh rule (only canceled/499 requests
  force a fresh route read). Upstream Routing/Usage cleanup is carried
  alongside the fork navigation reveal.
- **#3948 — retained and adapted.** Upstream `prev_response.go` now uses
  `newReplyEvents`; the fork's `conversationWriter` removal keeps the
  `captureResponseWriter` status/header tracking and attaches `events`
  directly to the capture writer. Protocol diagnostics and error-source
  display stay.
- **#3035, #3635, #3636, #3794, #7668, #8028, slow first token, build
  `-pN` — retained.** Upstream 0.1.6803 still lacks each behavior; focused
  regressions pass. Upstream #10287 user-configurable retry rules were
  reviewed against #3636/#3794 failover behavior.
- Prior suspensions (#3487 remainder, #3788, #3791, cooldown settings) and
  absorbed entries (#3417, #7864, #7867) remain unchanged.
- **Deployment.** Continue the 6631-p2 transaction tooling and use
  `--accept-only`; post-switch small-scope tests report findings without
  rolling back the deployed container. Built `magpie:0.1.6803-p1`
  (`sha256:8393ba95...`), isolated smoke matched 231 models / 39 providers /
  52 groups after recording catalog removals, and the switch finished
  `ACCEPTED` (200:3, 429:3, 0 5xx, 0 protocol errors, healthy, 0 restarts).
  Post-switch Chat/Responses/Anthropic small-scope tests all returned HTTP
  200. Evidence in [2026-12-20-6803](../../../docs/fork/evidence/2026-12-20-6803/README.md).

## Changes in v0.1.6631-p2

Same application source and production patches as `565b13607` with
VERSION=0.1.6631-p2. Only the deployment tooling and notes changed.
After three successful probes on p1 the final comparison found three
Kilo models moved to `delisted`. The previous container restarted healthy
but its shared catalog had changed, so the receipt said FAILED_ROLLBACK.
Per the owner on 2026-12-16, record catalog and setting changes without
blocking deployment. For this second switch use `--accept-only`.

## Changes in v0.1.6631-p1 (candidate)

Pinned v0.1.6631 at `baf6f86d6`, 260 upstream commits after v0.1.6497.
Carry the patch set from `8610f6225` and the late policy refusal fix
from `27e2240d7` (#10412). The clean tag loses the original code on
translated streams. Both translations and the malformed-input control
pass on this candidate. Keep the deployment transaction unchanged.

The initial baseline was 0.1.6343-p1. The 6497-p1 transaction recorded
FAILED_ROLLBACK after the final snapshot added
`commandcode-plan/meta/muse-ember-1.1`. The old container was healthy.

## Changes in v0.1.6497-p1 (candidate)

Pinned v0.1.6497 at `a26f89729`, 311 upstream commits after v0.1.6343.
The integration starts from `ac2866ed1`. Decisions against this tag:

- **#3635 narrowed.** Upstream `adb5bcf77` now chooses the right field for
  Chat effort. All three callers use its `withChatEffort`; drop the fork
  redirection through `withBodyEffort`. When both aliases were identical
  and the nested object held only effort, update both there. Otherwise
  a member mapping changed only the top level from high to xhigh and broke
  NVIDIA's retry. Keep the refusal guard for sole or richer controls.
- **#3948 adapted.** `d5e5cfdc9` replaced the reply buffer with pooled
  pages. Read the bounded copy through `capturedBody.bytes()` after
  `finishCapture`. Keep the committed status and protocol diagnostics.
  Drop unused timing labels and test both speeds added by `509a0a464`.
- **#3035, #3636, #3794 and #7668 retained.** Running the fork's public
  behavior tests against the clean tag reproduced grammar refusal, named
  parameter list, tool-count and duplicate replay failures respectively.
  Keep the precise matches and the existing failover rules.
- **#8028 retained.** Live model availability checks do not test GLM Flash
  schema support. Only grouped JSON schema requests skip that Raccoon model.
- **Slow first token retained.** The tag still counts two starts before a
  rest. Keep the first-miss ladder and provider cap, leaving group budgets,
  cancellations and upstream overload handling alone.
- **#3623, #3624 and #4385 retained.** Upstream's speed, editor and quota
  changes do not supply the ordered attempt list, reveal a trace from Usage
  or restore a full interrupted wheel step. Keep refresh limited to canceled
  requests. WebKit narrow-screen and return-position failures reproduce
  on the unpatched tag and 6343.
- **-pN retained.** The clean tag fails the fork's version comparison and
  release-range tests. #3417, #7864 and #7867 stay upstream-owned. The
  suspended entries below stay out. The separate plugin is unchanged.
- **Deployment.** The 6343 observation probe exhausted 256 tokens in the
  previous round. Allow 4096 and report an empty answer explicitly while
  preserving the one-POST and nonempty-answer requirements. The one-off
  6343 keep-running policy does not apply to 6497.

The Dec 15 6343 rerun passed in 2761 seconds with unchanged API snapshots,
59 successes, three free-tier limits, six client cancellations, zero 5xx
and zero protocol errors. Hindsight canceled the same route after about
240 seconds each time. The inspected calls were non-streaming. Keep the
streaming first-token policy scoped to streams and check this route again
after the switch.

On Go 1.26.8 the four gateway test shards ran 6,390 tests. The only
failure was the Claude caller-environment test, also failing upstream.
Focused race tests and all 84 deployment tests passed. The full workstation
short run on Go 1.27.5 also had a gateway timeout and failures in imgmask,
library, provider and redact. On 1.26.8 the remaining focused failures
(Claude environment/sign-in, Tesseract and WSL) reproduced on the tag.
64 routing/click and 34 usage speed/navigation browser tests passed.
The WebKit failures above remain open.

## Changes in v0.1.6343-p1 (candidate)

Pinned upstream `3e5d6c017` (tag v0.1.6343); 512 upstream commits over
production-based candidate 0.1.6054-p1 (`14c725b47`, verified identical to
the production docker1 6054-p3 build source). Merged with `--no-ff`; the
only textual conflict was the gateway-routing subsystem page, resolved
upstream-first (fork notes kept beside upstream's updated wording, no
duplicated paragraphs). Each retained patch was re-judged against the
actual problem on the pinned tag, not carried blindly:

- **#7867 — absorbed, removed.** Upstream `reasoning_sampling.go`
  (`openAIReasoningSampling`, #6388/#7867) now omits temperature and top_p
  for OpenAI reasoning models at effort other than none on OpenAI/Azure/
  Copilot rules — broader than the fork's Luna/Terra temperature-only fit.
  Fork `openAIReasoningTemperature` deleted; upstream
  `TestOpenAIReasoningSamplingScope` passes.
- **#4385 — retained as-is.** Upstream has no equivalent restore of a
  complete interrupted pixel-wheel step grouped per view; `givesBack`
  grouping and the explicit `forkPixelWheelBudget` (430) remain needed.
  `click-scroll`/`view-open-wheel` regressions pass except the two
  WebKit 420px zh/zh-TW unheard cases below.
- **#3623 — modified (narrowed).** Forcing a fresh route read on every
  Usage-detail open broke upstream's read-once expectation
  (`routing-deciding` “each route once”). Now only a canceled/499 request
  refreshes (`routeOf(id, t, r.canceled || r.status === 499)` in
  `usage/page.js`); finished requests reuse the cached read. Attempt
  history (including 499) and the relative proxy-mount fetch are kept.
  `routing-deciding` now passes fully; `usage-ledger-detail` passes
  except the pre-existing WebKit scroll-restore subtests.
- **Slow first token — retained.** Upstream `restSlow` still waits for
  repeated slow starts before resting; the fork's first-timeout rest and
  1m→1h ladder on the shared `slowRun` (`at`/`until`) remain necessary.
  `TestSlowStartBackoffToOneHour` passes.
- **Raccoon (#7668, #8028) — retained.** Upstream has neither the
  duplicate-reasoning collapse for SenseNova Flash Chat replay nor the
  group JSON-schema skip for `sn-glm-5-3-flash-p`. Both regressions pass.
- Others (#3035, #3635, #3636, #3624, #3948 diagnostics, #3794, build
  -pN) reviewed against the pinned tag and retained for the reasons in
  the table below; prior suspensions unchanged.

Test attribution for this round (workstation, Playwright 1.60):
targeted fork Go regressions and the deploy-script suite pass (83 tests).
`routing-deciding` passes after the #3623 narrowing; the canceled-chain
and proxy-mount cases in `usage-ledger-detail` pass in both engines.
Remaining UI reds are pre-existing on this host: the WebKit
`usage-ledger-detail` scroll-restore subtests and the WebKit 420px
`usage, opened, wheels unheard, zh/zh-TW` cases in `view-open-wheel`
fail identically on candidate and on the production 6054-p3 source
(focused rerun with the same file/assertions and each tree's assets).
`go test -short -tags nogui ./...` fails in seven packages
(agent, cli, gateway-timeout, gui, library, provider, redact) on this
host; each failing test was rerun focused — the test files are identical
to upstream `3e5d6c017` (or the sole diff is a comment), the failures
reproduce in the same form, and the gateway timeout case
(`TestOrderedGroupGivesTheConversationBackToItsFirstMember`) plus
`TestSessionReadsRoutes` pass focused, so none is a merge regression.
`scripts/deploy-docker1.sh` is byte-identical to the reviewed production
entry (sha256 `08136ac87a53688d678589e078a8d170254d621ad5ac5fa9d948eae439dfd93d`).

## Changes in v0.1.6054-p1 (candidate)

Pinned upstream `78138bad0` (tag v0.1.6054); 400 upstream commits over
production 0.1.5828-p1. This round supersedes the unaccepted 0.1.5962
candidate and re-resolves its two conflicts from the production source:
the routing client keeps the fork's fresh route lookup (#3624) on
upstream's sub-path relative API URLs, with a proxy-mount regression test
in `usage-ledger-detail.test.cjs`; the Usage page's route fallback fetch is
relative too; the gateway-routing subsystem page keeps the fork's patch
notes beside upstream's updated wording. Upstream's overload rest
(`restOverload`) shares `slowRun` with the slow-start map, so the struct
carries both `at` (upstream's last overload seen) and `until` (the fork's
slow-rest end); the fork's ladder and first-timeout cooldown are unchanged.
All retained patches were reviewed against the pinned tag and remain
necessary; #7864 stays absorbed (upstream f4c71833a is in v0.1.6054 and the
fork's Chat regression still passes). Prior suspensions are unchanged.

Test attribution for this round (workstation, Playwright 1.60 / webkit-2287):
`view-open-wheel.test.cjs` passes 162/162 on both engines, including the
`webkit routing opened-again unheard de 1000px` case that blocked the 5962
candidate; that blocker does not reproduce here. `routing-deciding.test.cjs`
fails its "each route once" assertion (10/40, both engines, all languages)
because #3623's retained Usage detail refreshes the route on every open
(`routeOf(id, t, true)` in `usage/page.js`); production 0.1.5828-p1 fails the
same test identically and pristine v0.1.6054 passes it, so this is a retained
patch's deliberate freshness against upstream's dedup expectation, not a
merge regression, and the fork behavior is kept unchanged. The
`usage-ledger-detail` webkit scroll-restore subtests (en, zh) fail identically
on the candidate, production source and pristine upstream in this browser
environment; chromium passes, including the new proxy-mount regression. The
short Go suite's failing set is a subset of pristine v0.1.6054's on this host
(agent/cli/provider environment probes, redact and gateway marshal escaping
under this toolchain, plugin/library fake-registry probes); the gateway
package timeout under parallel package load passes focused
(`TestOTelExportsBodiesWhenOn`, `TestSessionReadsRoutes`). All 83
deployment-script tests and the three named retained-patch regressions pass.

## Changes in v0.1.4335-p1 (candidate)

Pinned upstream `cb4ad12bd`; [semantic review](../../../docs/fork/evidence/2026-11-17-4335/patch-review.md).
1,153 upstream commits; four textual conflicts resolved to keep both sides'
behaviors; all eight retained issue behaviors still necessary, prior
suspensions unchanged. The only new fork code is the named
`forkPixelWheelBudget` line in `internal/gui/core_budget_test.go` that
accounts for #4385's retained wheel bytes in the core script budget.

## Changes in v0.1.3622-p1

Pinned upstream `025123431c`; [semantic review](../../../docs/fork/evidence/2026-11-11-3622/patch-review.md).
411 upstream commits; eight retained issue behaviors still necessary, prior suspensions
unchanged, no new runtime fork patch. Upstream's lazyre refactor was carried into the
retained patterns. Upstream's new Usage request page replaces the in-table expanding row;
#3624's reveal, #3623's attempts and #3948's labels follow the page. A `chown` incident
blocked the first switch; after owner-confirmed single-path repair the transaction
accepted at 18:04:37 UTC and published `sha256:cd3f4290fd…`. Full 46-minute observation
was shortened by owner direction. [Evidence](../../../docs/fork/evidence/2026-11-11-3622/README.md).

## Changes in v0.1.3336-p1

Pinned upstream `c6bdc172a`; [semantic review](../../../docs/fork/evidence/2026-11-09-3336/patch-review.md).
The eight retained issue behaviors remain necessary and their functional delta
is unchanged: 12 files, plus a separate trace.go comment repair (13 non-test
internal paths, +250/-44). No new runtime fork patch is added. Prior suspensions
remain. Upstream streaming failure envelopes, gateway-key concurrency, model
headers/settings and session context navigation are preserved.

The selected eight browser fixtures pass 208 tests. One Go run passes 88 packages
and 26,094 tests/subtests; Linux nogui build/vet, one selected race run and 80
deployment tests pass. The complete GUI matrix was deliberately not run.
The separate Cloudflare Workers AI plugin remains 0.0.5.
[Actual scope and evidence](../../../docs/fork/evidence/2026-11-09-3336/README.md).

## Test scope for rolling integration

User direction,2026-11-09: keep validation proportional to the change. Run the
retained-patch and affected-path regressions, production Linux checks, image
smoke, API snapshot acceptance, real inference and the existing observation.
Playwright covers selected affected pages in both engines; a complete GUI matrix
is reserved for a broad regression that needs it or an explicit request.
Record unrelated upstream/UI failures separately. Test/documentation-only
changes do not trigger another complete Go/build/replay cycle when the runtime
and relevant inputs are unchanged. State the actual tested scope in the evidence.

## Retained and suspended patches

| Patch | Decision | Behavior / reason |
| --- | --- | --- |
| Chat tool conflict | retain (7744) | See e6b80acf0 and TestChatToolConflictResponses above. |
| #3035 | suspend (7060) | Upstream #10991 (`0e78cae4c`) reworked `refusesFormat` to exclude per-request schema/grammar errors (`formatSchemaInvalid` matches `grammar`), neutralizing the fork's `guided_grammar\|compile_grammar` downgrade and contradicting the fork grammar tests. Suspended per upstream-first policy; upstream #10991 adopted. SenseNova grammar errors now return the 400 to the client. |
| #3487 | suspend remainder | Upstream changed the amount model and zero-count rules; do not carry competing unknown/zero interpretations or its associated old fixtures. |
| #3635 | retain | Upstream #6132 recognizes NVIDIA’s named optional fields. Keep the fork’s safe removal and synchronization of equivalent reasoning settings. |
| #3636 | retain | Unresolved explicit parameter lists fail over without resting accounts. |
| #3624 | retain | Usage navigation reveals the selected trace. |
| #3788 | narrowed in p2 | Independent `nonStreamTimeout` covers a held whole reply. The old `FirstToken` extension stays suspended. Keep streaming, single-candidate and 540-second walk rules. |
| #3791 | suspend | The old patch counted client cancellations toward hard model holds. A 499 still ends the walk without a new rest. Only a gateway deadline can trigger the new handoff. |
| #3948 | retain diagnostics only | Retain bounded non-streaming envelope checks and the committed HTTP status. Ordinary vendor/session labels and speed tooltips follow upstream; protocol/client-reported failures identify their source. |
| #3794 | retain | Tools on demand does not cover arbitrary external client tools or guarantee vendor limits. Keep full-tool fallback. |
| #3623 | retain, narrowed (6343) | Expanded Usage details show ordered recorded attempts, including 499. Only canceled/499 requests force a fresh route read; finished requests reuse upstream's cached read, which restores `routing-deciding` “each route once” without touching its assertion. |
| Cooldown settings | suspend | Layered policy, changed defaults and release semantics compete with current upstream rest rules. Editor/API and runtime overrides are removed together. |
| #3417 | absorbed | Upstream configurable Codex reset lead remains; fixed-lead fork stays removed. |
| #4385 | retain | Restore the full interrupted pixel-wheel step from its origin, grouped per view; preserve native progress and keep touch/non-pixel restoration unchanged. Source `fix/webkit-delayed-wheel`. The 4335 round adds `forkPixelWheelBudget` to `internal/gui/core_budget_test.go` so the retained core bytes are explicit. |
| #7668 | retain | On Raccoon SenseNova Flash streaming Chat replay, collapse identical assistant reasoning aliases and preserve distinct values and tool history. |
| [#7864](https://github.com/yetone/magpie/issues/7864) | absorbed | Upstream [f4c71833a](https://github.com/yetone/magpie/commit/f4c71833a2ee34291decd4f3c0dcd7c4173b4a2c) removes Magpie call-ID marks across native relays. The original Chat regression still passes. |
| [#7867](https://github.com/yetone/magpie/issues/7867) | absorbed | Upstream `reasoning_sampling.go` (`openAIReasoningSampling`, #6388/#7867) now omits temperature and top_p for OpenAI reasoning models at effort other than none, on OpenAI/Azure/Copilot rules — broader than the fork's Luna/Terra temperature-only fit, which was removed in the 6343 round. Upstream `TestOpenAIReasoningSamplingScope` covers it. |
| [#8028](https://github.com/yetone/magpie/issues/8028) | retain | Skip Raccoon GLM Flash for group JSON schema output; preserve the schema for other members. Check `TestRaccoonSchemaGroup`. |
| [#10412](https://github.com/yetone/magpie/issues/10412) | absorbed | Upstream `1fb7b5db4` preserves the flagged `invalid_prompt` code when the streamed message carries the policy-refusal words (`TestLateInvalidPromptKeepsCode`); the fork's `27e2240d7` patch was removed in the 6803 round. |
| Slow first token | retain | On the same model and account/key, start at one minute, double after each expired rest, and cap at one hour. Preserve provider opt-outs and lower caps. |
| build -pN | retain | Update checks and release notes compare the base version. |
| plugins PR #366 | separate | Keep production Cloudflare Workers AI package 0.0.5. No package downgrade or test-only rebuild. |

The retained delta is reviewed against the pinned tag, including callers,
fixtures, GUI and subsystem references. Source commit ancestry and issue state
are evidence, not the sole retirement test. Tests must exercise current public
behavior; baseline failures do not automatically authorize deployment.

## Deployment checks

**Required for every production upgrade (#10412, 2026-12-16).** Run
`TestLateInvalidPromptKeepsCode` against the pinned upstream revision
(apply the test alone if needed) and the final candidate. Verify both
Messages and Chat keep the error code, message and partial text, with
one refused attempt and no account rest. Run `TestPolicyRefusalShapes`
to distinguish malformed input. Check that both tests actually ran.
Keep the fix until upstream or a replacement passes these checks.
Record the revision and results before retiring it. If a merge conflicts,
adapt the fix or hold the release until the behavior is verified.

1. Keep baseline, acceptance and any final snapshots and diffs private on docker1.
2. An optional `--expected-snapshot` is bound to the immutable target image.
   Record changes to models, providers, groups and settings for diagnosis.
   Those differences alone never block a switch or trigger a rollback.
3. Keep checking authentication, API responses and real inference. A missing
   legacy `/api/cooldown` endpoint is recorded as null.
4. Respect `/var/lib/magpie-deploy/BLOCKED` for unresolved operational failures.
5. Use the host lock, stopped-volume backup and immutable container/image
   assertions. The default observation runs three probes over 46 minutes.
   For an owner-requested immediate finish, `--accept-only` checks health,
   APIs and one real inference, then records ACCEPTED with zero observation
   seconds. A failed check triggers rollback unless --no-rollback is explicitly set. In forward-only mode notify first, preserve state and prepare a new build.
6. Only with explicit external publication authorization, publish the exact healthy production image to Docker Hub as part of each
   rollout after initial acceptance and real inference. Push the version and
   `latest`, update the [Docker Hub overview](../../../docs/fork/docker-hub.md) with
   the running version, source, and the issue, PR or fork commit and behavior
   of each carried fix. Read back both public manifest digests and the public
   overview before reporting publication. If observation rolls production
   back, point `latest` and the overview back to the verified running image.
7. Promote `production/stable` and `deployed/<version>` after the transaction
   exits successfully with a matching PASSED result and healthy live IDs.

## Deployment history

- Historical release: **0.1.3336-p1**, upstream v0.1.3336, source
  [`b7b5539de`](https://github.com/skygunner/magpie/tree/deployed%2F0.1.3336-p1).
  Accepted 2026-11-08 17:04:38 UTC after 2761.072 seconds, 11 healthy samples
  and 3 successful real inference probes. Acceptance and final snapshots
  match 268 models, 32 providers, 49 groups; zero unexpected fields.
  Zero restarts, OOM, 5xx and protocol errors. The exact accepted manifest is
  published as 0.1.3336-p1 and latest; the old container and backup are retained.
- [Full deployment history and earlier patch notes](../../../docs/fork/history.md#deployment-history).
- [Final source gate](../../../docs/fork/evidence/2026-11-09-3336/gate-result.json),
  [selected browser scope](../../../docs/fork/evidence/2026-11-09-3336/gui-result.json),
  [production result](../../../docs/fork/evidence/2026-11-09-3336/deployment-result.json),
  [published manifest/config digests](../../../docs/fork/evidence/2026-11-09-3336/published-digest.json).

## Known boundaries

- The 0.1.3336-p1 round's eight selected browser fixtures passed all 208 tests. A complete GUI
  matrix and cross-platform desktop checks were not run. The previous broad 3295
  findings remain [historical evidence](../../../docs/fork/evidence/2026-11-08-3295/gui-review.json);
  this scoped run does not establish whether every old finding persists or is fixed.
  Physical Mac/WKWebView/trackpad behavior and exhaustive live-vendor coverage
  remain outside this round's validation.

- The fork's layered cooldown editor/API and hard holds for client cancellations
  remain suspended. The old design is [archived](../../../docs/fork/archive/cooldown-settings.md).
  Only the local candidate above adds a non-streaming group deadline.
- Cloudflare Workers AI is a separate plugin, kept at 0.0.5 for this production
  release. Plugin PR #366 is not a Magpie runtime patch.

Workspace layout, source branches and maintenance:
[the fork guide](../../../docs/fork/README.md). This file contains current decisions;
old test details and deployment records belong in the history/evidence pages.

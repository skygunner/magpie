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
- Production is **0.1.5828-p1**, upstream v0.1.5828, image source
  `05d1065f0a4b89f4a97353ddc04060be4aa63305`. The deployment passed catalog parity,
  real HTTPS inference and 46 minutes of observation.
  [Integration and deployment evidence](docs/fork/evidence/2026-12-06-5828/README.md).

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

Pinned upstream `cb4ad12bd`; [semantic review](docs/fork/evidence/2026-11-17-4335/patch-review.md).
1,153 upstream commits; four textual conflicts resolved to keep both sides'
behaviors; all eight retained issue behaviors still necessary, prior
suspensions unchanged. The only new fork code is the named
`forkPixelWheelBudget` line in `internal/gui/core_budget_test.go` that
accounts for #4385's retained wheel bytes in the core script budget.

## Changes in v0.1.3622-p1

Pinned upstream `025123431c`; [semantic review](docs/fork/evidence/2026-11-11-3622/patch-review.md).
411 upstream commits; eight retained issue behaviors still necessary, prior suspensions
unchanged, no new runtime fork patch. Upstream's lazyre refactor was carried into the
retained patterns. Upstream's new Usage request page replaces the in-table expanding row;
#3624's reveal, #3623's attempts and #3948's labels follow the page. A `chown` incident
blocked the first switch; after owner-confirmed single-path repair the transaction
accepted at 18:04:37 UTC and published `sha256:cd3f4290fd…`. Full 46-minute observation
was shortened by owner direction. [Evidence](docs/fork/evidence/2026-11-11-3622/README.md).

## Changes in v0.1.3336-p1

Pinned upstream `c6bdc172a`; [semantic review](docs/fork/evidence/2026-11-09-3336/patch-review.md).
The eight retained issue behaviors remain necessary and their functional delta
is unchanged: 12 files, plus a separate trace.go comment repair (13 non-test
internal paths, +250/-44). No new runtime fork patch is added. Prior suspensions
remain. Upstream streaming failure envelopes, gateway-key concurrency, model
headers/settings and session context navigation are preserved.

The selected eight browser fixtures pass 208 tests. One Go run passes 88 packages
and 26,094 tests/subtests; Linux nogui build/vet, one selected race run and 80
deployment tests pass. The complete GUI matrix was deliberately not run.
The separate Cloudflare Workers AI plugin remains 0.0.5.
[Actual scope and evidence](docs/fork/evidence/2026-11-09-3336/README.md).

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
| #3035 | retain | Keep the explicit guided-grammar format downgrade. The bare Invalid request extension is suspended; opaque errors follow upstream. |
| #3487 | suspend remainder | Upstream changed the amount model and zero-count rules; do not carry competing unknown/zero interpretations or its associated old fixtures. |
| #3635 | retain | Upstream #6132 recognizes NVIDIA’s named optional fields. Keep the fork’s safe removal and synchronization of equivalent reasoning settings. |
| #3636 | retain | Unresolved explicit parameter lists fail over without resting accounts. |
| #3624 | retain | Usage navigation reveals the selected trace. |
| #3788 | suspend | Upstream now owns the changing group-budget/slow-start rules; use its current streaming-only FirstToken behavior. The 540s total budget is not an equivalent non-streaming deadline. |
| #3791 | suspend | Fork deliberately counts client cancellation and imposes hard model holds; upstream cancellation attribution and resting-candidate policy differ. |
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
| Slow first token | retain | On the same model and account/key, start at one minute, double after each expired rest, and cap at one hour. Preserve provider opt-outs and lower caps. |
| build -pN | retain | Update checks and release notes compare the base version. |
| plugins PR #366 | separate | Keep production Cloudflare Workers AI package 0.0.5. No package downgrade or test-only rebuild. |

The retained delta is reviewed against the pinned tag, including callers,
fixtures, GUI and subsystem references. Source commit ancestry and issue state
are evidence, not the sole retirement test. Tests must exercise current public
behavior; baseline failures do not automatically authorize deployment.

## Deployment checks

1. Preserve acceptance evidence before deciding: baseline.json, acceptance.json,
   acceptance-diff.json, final.json and final-diff.json are private on docker1.
2. An optional --expected-snapshot file contains reviewed baseline/candidate
   snapshots and the immutable target_image_id. A changed baseline or image
   refuses before stopping production. Unexpected candidate differences roll back.
3. `/api/cooldown` exists only in older fork builds. Its deliberate removal is
   represented as null in the snapshot, not silently ignored. Other HTTP failures
   remain errors. Authentication, providers, groups and caller-visible models stay
   checked, with explicitly reviewed model exposure changes only.
4. `/var/lib/magpie-deploy/BLOCKED` prevents a switch. Leave it present while an
   unexplained acceptance difference remains; clear it only after isolated
   reproduction and final-commit tests. Integration may continue while blocked.
5. Build one image from the tested commit. Run the existing detached transaction
   with a host lock, stopped-volume backup, immutable container/image assertions,
   acceptance, three real inference probes and 46-minute observation. Any failure
   rolls back and verifies the previous container; preserve candidate config.
6. Publish the exact healthy production image to Docker Hub as part of each
   rollout after initial acceptance and real inference. Push the version and
   `latest`, update the [Docker Hub overview](docs/fork/docker-hub.md) with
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
- [Full deployment history and earlier patch notes](docs/fork/history.md#deployment-history).
- [Final source gate](docs/fork/evidence/2026-11-09-3336/gate-result.json),
  [selected browser scope](docs/fork/evidence/2026-11-09-3336/gui-result.json),
  [production result](docs/fork/evidence/2026-11-09-3336/deployment-result.json),
  [published manifest/config digests](docs/fork/evidence/2026-11-09-3336/published-digest.json).

## Known boundaries

- The 0.1.3336-p1 round's eight selected browser fixtures passed all 208 tests. A complete GUI
  matrix and cross-platform desktop checks were not run. The previous broad 3295
  findings remain [historical evidence](docs/fork/evidence/2026-11-08-3295/gui-review.json);
  this scoped run does not establish whether every old finding persists or is fixed.
  Physical Mac/WKWebView/trackpad behavior and exhaustive live-vendor coverage
  remain outside this round's validation.

- The fork's layered cooldown editor/API and non-streaming timeout/cancellation
  model policies are suspended. Current behavior follows upstream; the old
  feature's design is [archived](docs/fork/archive/cooldown-settings.md).
- Cloudflare Workers AI is a separate plugin, kept at 0.0.5 for this production
  release. Plugin PR #366 is not a Magpie runtime patch.

Workspace layout, source branches and maintenance:
[the fork guide](docs/fork/README.md). This file contains current decisions;
old test details and deployment records belong in the history/evidence pages.

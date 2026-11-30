# Magpie upstream follow-up — 2026-11-30

Completed the interrupted 2026-11-29 sweep after resuming the missing requests. Previous watermark `2026-11-28T18:51:49Z`. Use **`2026-11-29T08:01:33Z`** as the next watermark to preserve overlap. The baseline fetch finished `2026-11-29T18:15:26Z`. The supplementary first review ran `2026-11-29T18:13:20Z` to `18:13:40Z`.

## Coverage

357 baseline issues and 14 supplementary issues, all 371 complete, with 1,113 issue, paginated comment and timeline payloads and zero missing. The current scheduled task reconciles the baseline with fork branches and delivery records on each run. The 14 [confirmed mappings](inventory-additions.json) came from corresponding numbered fix branches on the fork, verified against GitHub issue types and commit titles. PR #1258 did not qualify. These 14 issues had no comment or timeline event after the previous watermark. Their full histories include six open and eight closed issues. Upstream adopted fixes for #3852, #3868, #3871 and #3883 or #3887 according to issue discussion, with reported scope varying by issue. #3894 remains open with distinct Claude Desktop and Codex symptoms. The [supplementary evidence](evidence/additions-first-review.json) retains the issue and event links.

## Follow-up

- #2838 received a reference from #8150. Reviewed the community candidate `c8fc962071cf0ea64cf2720051d677a35beb373d`. The six-case test passed, the ablation restoring its base `account.go` failed in three cases, and Linux `nogui` build passed. The candidate uses `planDisplayName`, which the reported Max 5x sample lacks. That sampled case still requires reading the matching saved account's `organizationRateLimitTier`. No live account or current-main integration was tested. [English reply](https://github.com/yetone/magpie/issues/2838#issuecomment-7260314083) · [Readback and SHA-256](evidence/2838/readback.json) · [Checks](evidence/2838/checks.log) · [Ablation](evidence/2838/ablation.log)
- #3656 and #3745 were already closed. The references `933fcc23` and `ffc12fa9` cover adjacent tray-tooltip masking and dismissed Library failure-card states, respectively. #5290 was cited as an existing test fixture failure in a community MCP synchronization change. It was not the subject of that patch.
- The baseline had three already recorded replies in the overlap window, one issue cross-reference and three commit references, with no new closures, reopens or linked PRs. Both comment endpoints agreed on the visible IDs for #2744 and #3621 despite issue-counter differences. [Baseline evidence](evidence/baseline-sweep.json)

Git HTTPS certificate verification failed. Remote refs and docs were verified through the authenticated GitHub API, which also published the documentation with an expected-head check. Local certificate verification remained enabled. The original working tree's staged and unstaged changes were left in place.

## Additional reconciliation of unnumbered branches

Seven more upstream issues were matched to unnumbered fork fix branches using delivery records or commit history: #7668, #7864, #7867, #8028, #3540, #3305 and #3037. Their issue details and complete comment and timeline pages were fetched in the follow-up pass, with no missing payloads and no activity after the previous watermark. The total checked is **378 issues** and 1,134 payloads. #3540 has a fork patch but no issue reply; #3305 and #3037 already have upstream disposition, so retain their mappings without reopening the work. [Unnumbered branch mappings](unprefixed-additions.json)

## Later sweep

See [the 18:53 UTC sweep](followup-1853.md) and its [nine reconciled issue mappings](reconciled-additions.json).

## 00:01 UTC sweep

Previous completed watermark `2026-11-29T18:53:06Z`. Next watermark `2026-11-30T00:01:23Z`, the start of this sweep. All **387 issues** and **1,161 endpoints** completed with zero missing IDs and zero endpoint failures. GitHub returned 328 open and 59 closed issues, 1,079 visible comments and 3,887 timeline entries. For #2744 and #3621, the issue counters still differ from the visible totals, but the comment IDs agree between comments and timeline. [Event evidence](evidence/sweep-0001.json)

Compared 424 `fix/*` heads, unique commits on changed branches, historical delivery records and public delivery replies. No new issue IDs were confirmed. The historical ledger supplied 104 branch mappings for 103 already-covered issues with missing branch fields, including 95 whose delivery commits are ancestors of the current fork refs. The remaining nine have ledger or reply evidence and are marked without ancestry confirmation. #1072, #1073 and #1258 are PRs. #3327 has an investigation record but no confirmed delivered fix. The group-disabled-contrast fixture change still has no confirmed distinct issue. [Branch mappings](evidence/branch-mappings-0001.json)

The captured increment had five fork-commit references (#3417, #3476, #3479, #3501, #4715) and two references to #3634 from #8237 and #8239. No newly captured comments, comment edits, closes, reopens or linked PRs. Replies sent during this run are recorded below and may appear on the next overlap scan.

### Fork updates and verified replies

All five candidate branches below use the upstream `d165cca2acba98aa26ce278cd03c38e12dda3dd0` snapshot captured for this run. Upstream advanced during validation. Checks apply to the cited commits and baseline. Rewrites used exact remote leases, and every remote branch and reply was read back.

| Issue | Fork and verification | Original issue reply |
| --- | --- | --- |
| #4144 | `fix/4144-scanframes-resync` at `86f02fc5`; ordinary damaged compression fixture red/green, Sessions and Usage suites, targeted race, vet and `nogui` build. The prior frame-tail approach remains rejected. | [Chinese](https://github.com/yetone/magpie/issues/4144#issuecomment-7265113332) |
| #2785 | `fix/2785-window-place-before-screens` at `2ba6e8f6`; Linux GTK red/green, vet and `nogui` build. The GUI package failed `TestSessionReadsRoutes`; no native macOS compile or full upgrade/restart run. | [Chinese](https://github.com/yetone/magpie/issues/2785#issuecomment-7265116561) |
| #5150 | `fix/5150-lane-test-owner-isolation` at `31726ec2`; foreign-owner fixture red/green, targeted race, vet and `nogui` build. GUI Go package failed `TestSessionReadsRoutes`; that test passed alone on clean main. | [English](https://github.com/yetone/magpie/issues/5150#issuecomment-7265084860) |
| #2729 | `fix/2729-gateway-deepseek-s-search-api` at `d6c06f1d`; simulated Magpie search and Responses-to-Anthropic regressions both went red with baseline restored, then passed. Neighboring search cases, vet and Linux build passed. The Gateway package failed `TestClaudeClientCacheAbsentUnchanged` (also reproduced in the clean baseline) and hit its 10-minute timeout. No vendor credentials used. | [Chinese](https://github.com/yetone/magpie/issues/2729#issuecomment-7265128190) |
| #3417 | `fix/codex-expiry-window` at `7f3813630`; completed source formatting and localized copy, verified the local HTTP regression, targeted checks, vet and Linux build. Relevant Go packages had pre-existing failures in baseline-targeted comparison and a Gateway full-run timeout. Browser matrix 99/102; all three WebKit failures also occurred on clean upstream. No real card consumed. | [Chinese](https://github.com/yetone/magpie/issues/3417#issuecomment-7265135931) |

The existing `fix/gui-fixtures-3295` head `4157e2ae` passed all 70 targeted Linux Chromium and WebKit tests from `key-replace`, `usage-focus-steady` and `side-toggle`. [#3476 reply](https://github.com/yetone/magpie/issues/3476#issuecomment-7264991240) covers the redraw assertion and leaves the original high-load timeout open. [#3501 reply](https://github.com/yetone/magpie/issues/3501#issuecomment-7264991698) records the atomic Usage tab read. [#4715 reply](https://github.com/yetone/magpie/issues/4715#issuecomment-7264992239) records simulated macOS and the separate Linux no-transition case. #3479 has a community patch in the same direction and no maintainer request to repost. The maintainer's “Not taking it” refers to taking the issue, which does not establish a rejection of every patch. No new #3479 reply.

### Remaining follow-up

- #3331 was absorbed upstream. #4945 is closed for the original report; the older fork's adjacent note-insertion case still lacks a current end-to-end reproduction. #4385 had no maintainer request. #3213 still awaits a decision between model-level and account-level behavior, and the separate local rebase already has edits. #1682 still needs evidence that the keyless plugin uses the same path as the old custom-login fix. #3948 stays open with no new request.
- #3655 and #2878 community patches were independently ported to `d165cca2a` for targeted red/green checks. The former covers namespaced `write_stdin` and string session IDs; the latter reaches routing via the current Qoder plugin's allowance path. Existing community branches remain the references and no duplicate fix was published. The earlier thread already has community validation. [#3655 evidence](evidence/3655/community-validation.md) · [#2878 evidence](evidence/2878/community-validation.md)
- #3634's new references are different failure stages: #8237 times out executing a navigation click after the element was stable, and #8239 times out waiting after Apply. The original #3634 patch remains scoped to opening the Add Provider sheet under load. The port `c62af13a` is archived as a [candidate diff](evidence/3634/candidate.diff). Adjacent browser verification did not complete, so the existing fork ref and issue reply were left in place. The review agent attempted a process-name-wide stop during teardown and was stopped. No round-owned browser processes remained. The effect on unrelated browser processes could not be verified.

The original worktree status, staged and unstaged diff hashes, and other registered worktrees matched the start-of-run snapshot. Git TLS verification remained enabled.

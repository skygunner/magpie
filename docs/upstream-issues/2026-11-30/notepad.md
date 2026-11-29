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

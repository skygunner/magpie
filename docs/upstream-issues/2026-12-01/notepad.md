# Magpie upstream follow-up — 2026-12-01

This run extends the 2026-11-30 inventory. The verified upstream `main` target is `d257a524e1f397e0731df4853b3943c869a2c22f` (tag `v0.1.5290`); the latest published release checked is `v0.1.5278` (`a4e430fdfd5c04ef22b97ed0a1e0c010572cc553`). The full issue history sweep is in [sweep evidence](evidence/sweep-summary.json).

## Correction to the first refresh

The first refresh mistakenly treated the fork's `main` (`3ff1b38`) as upstream `main`. Ninety-five candidate heads were briefly published on that base, and seven issue replies described it incorrectly. After checking the actual upstream remote, all 95 heads were reapplied cleanly onto `d257a524`; the corrected head SHAs, exact remote leases and verification results are recorded in [the current rebase ledger](evidence/rebase-current-upstream.tsv). The fork refs and issue replies were then corrected. The original shared worktree and its active cherry-pick remain untouched.

## Coverage and disposition

- All 387 tracked issue histories were fetched: 15 new comments, 26 commit or issue references and three reporter-confirmed closures. The #3392 confirmation was already posted and read back as [comment 7306661597](https://github.com/yetone/magpie/issues/3392#issuecomment-7306661597).
- Reconciled 424 fork `fix/*` heads against upstream `d257a524`. Four patches were already patch-equivalent; 420 had unmatched commits. The original 169 conflicting candidates were left unchanged; ten further candidates conflicted in the initial expanded pass and were also left unchanged. See [current patch comparison](evidence/upstream-patch-check-current.tsv).
- Refreshed 94 earlier candidates and added #3648, for 95 clean rebases onto upstream `d257a524`. All 95 fork refs were updated under exact leases and read back. Ten expanded candidates and the 169 earlier conflicts remain for issue-specific review.
- Seven focused checks passed on the corrected heads: #3302's two embedding regressions, the full #4144 Sessions package, #2729 search routing, #2785 GTK restoration, #3417 expiry, #5150 lane isolation, and #3648 handover. Logs are in `test-logs-current/`.
- #2785, #3302 and #4144 remain absent from upstream `main` and release `v0.1.5278`; the evidence is in [integration checks](evidence/integration-checks.json).
- The 90 unique issues mapped to the 95 refreshed branches were open when checked. See [issue states](evidence/pinned-issue-states.json).

## Replies

After correcting the upstream base, correction replies were posted and read back for #2729, #2785, #3302, #3417, #3648, #4144 and #5150. Their exact bodies, links and timestamps are in [correction reply evidence](evidence/correction-readbacks.json); the first replies are retained in [initial reply evidence](evidence/reply-readbacks.json). The #2785 correction says the test ran on Linux GTK and no native macOS build or runtime check was done. The corrections explicitly identify and fix the earlier mistaken-base statements.

The reporter confirmations #3143, #3144 and #3266 were already recorded and were not repeated.

## Boundaries

No changes were made on the original shared worktree. The remaining conflicting candidate branches were preserved for issue-specific review. This report records the initial target error and its correction rather than hiding it.

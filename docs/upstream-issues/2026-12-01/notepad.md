# Magpie upstream follow-up — 2026-12-01

This run extends the 2026-11-30 inventory and rebases clean fixes to the fork's captured upstream `main` at `3ff1b38e341a18d1f2cc111aae543afbfc57e721` (the fork's `main`, ahead of `yetone/magpie/main` at this observation). The latest upstream main observation was `3ff1b38`, and the latest release checked was `v0.1.5275` (`61c2da9b371168fcf27607c2489127b485e1c16a`). These are observation-time pins; upstream can advance. The complete 387-issue, comments and timeline sweep is in [sweep evidence](sweep-summary.json).

## Coverage and disposition

- All 387 tracked issue histories were fetched; 15 new comments, 26 commit or issue references and three reporter-confirmed closures were recorded. The #3392 confirmation was already posted and read back as [comment 7306661597](https://github.com/yetone/magpie/issues/3392#issuecomment-7306661597).
- Reconciled 424 fork `fix/*` branches against the pinned upstream. Four branch patches were already patch-equivalent upstream. The other branches remain mapped in the sweep inventory; 169 candidate branches with merge conflicts were left unchanged.
- Refreshed 94 earlier clean rebases and checked 11 more existing candidates against the pinned snapshot. The additional #3648 handover branch also rebased cleanly. Ten of these 105 candidates conflict with the pinned upstream and remain untouched. The other 95 produce clean rebased heads. Details and old heads are in [pinned rebase ledger](rebase-pinned.tsv); the broad patch comparison is in [upstream patch check](upstream-patch-check.tsv).
- Seven targeted checks passed on the rebased heads: #3302 embedding indices (2 regressions), #4144 Sessions (package suite), #2729 DeepSeek search routing, #2785 GTK window restoration, #3417 Codex expiry, #5150 lane owner isolation and #3648 development backend handover. Per-command output is in `test-logs/`.
- Confirmed #2785, #3302 and #4144 remain absent from the then-current latest release. Checks and source extracts are preserved in [integration evidence](integration-checks.json).
- All 90 unique issue links represented by the 95 publishable branch heads were live open issues when checked; the detailed state snapshot is [here](pinned-issue-states.json).

## Replies

Replies for #2729, #2785, #3302, #3417, #3648, #4144 and #5150 were posted and each exact body was read back; links, timestamps and bodies are in [reply evidence](evidence/reply-readbacks.json). The #3648 update was added after its handover regression passed on the rebased head. The three reporter confirmations #3143, #3144 and #3266 were already recorded and were not repeated. The #2785 reply states that verification was Linux GTK and does not establish a native macOS run.

## Boundaries

The original shared worktree and its active cherry-pick were preserved. No commits were made on the shared worktree. The remaining conflicts are deferred for issue-specific review rather than guessed through.

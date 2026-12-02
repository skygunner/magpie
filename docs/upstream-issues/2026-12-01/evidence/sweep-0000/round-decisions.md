# Round decisions — 2026-12-02 00:00 UTC sweep

Watermark handling: previous published cutoff 2026-11-30T00:01:23Z retained (overlap by design). Fetch start recorded 2026-12-01T00:00:55Z (round start). All 387 issues fetched: 1161/1161 endpoints, zero failures, missing=[].

## External activity found

- **#3302** (chrisjian, 2026-11-30T14:44:11Z, comment 7281847982): confirms the bug on upstream release 0.1.5212 — `/v1/embeddings` two inputs, `data[0]` omits `index`, clients crash; names our fork fix `fix/3302-embedding-indices` (02a461098) as not landed. ACTION taken: rebase the fix onto current upstream main, push, reply. (Agent in progress.)
- **#5069** (upstream commit c223e90c referenced the issue 2026-12-01T22:44:16Z): commit message notes TestDesktopExec and TestDesktopHandlerNeedsItsEntryAndProgram red on Windows at origin/main 5bcdf706d (#5069, #6068) — upstream's own run, not a fix for the issue. Our skip remains necessary (see evidence/5069/notes-override.md). No action.
- **#4144** (ggbdpq, 2026-11-30T15:50:00Z, comment 7283667351): community member rebased their freshness branch onto 008b7200b and re-verified; no request to us. No action.
- **#2785** (pluo, 2026-11-30T03:54:38Z): "let me know once the fix is released" — already recorded; upstream release still lacks the fallback, so no notification yet. No action.
- **#3392** (guqing, edited 31s after creation): same confirmation we already recorded. No action.
- Cross-references in the window (#2207←#8288 feature, #2741←#8255 distinct bug, #2761←#8485 distinct timing failure, #2808←#6068/#8466, #3479←#8283, #3513←#8404 related-listing only, #3579←xb0or tray-refresh commit (different topic), #3785←wlynxg tooltip commit (upstream already shipped our patch in v0.1.1771, confirmed), #5239←five community issues, #5341←#8466 test background, #5681←upstream #8256 pricing commit): all are test-background, distinct issues, or already-resolved; none asks us to act. No action.

## Scope/reconciliation

- 147 candidate new mappings from branch-name reconciliation all turned out to be already in the 387-item inventory; #1258 is a PR number (excluded). 14 known baseline gaps (3512/3847/.../3902) are all present in the 387 inventory and confirmed still without our public replies — they are tracked as delivered-without-reply items, unchanged from prior rounds.
- No new confirmed delivery mappings this round.

## Known limitations

- Comment-count mismatches #2744 (2 vs 1) and #3621 (0 vs 1) persist; visible comment IDs match timeline IDs in both.
- The 169 historical conflict candidates' original per-item list remains unlocated; the ten recorded conflicted branches were triaged last round and several are already absorbed upstream (#3561 proxy download, #4136 WSL probe lock) — full list in prior round's evidence.

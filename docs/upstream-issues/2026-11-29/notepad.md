# Magpie upstream follow-up — 2026-11-29

The 357-issue inventory is at `17c9e4c4d621ad67aecabddd101bb7397dc0d2d9`. The previous watermark was `2026-11-28T03:17:19Z`. The sweep fetched all 1,071 issue, paginated comment and timeline payloads from `2026-11-28T18:51:49Z` through `2026-11-28T19:00:32Z`, with zero missing. The comment and timeline endpoints agreed on visible comment IDs for #2744 and #3621 even though their issue-level counters differed. Use **`2026-11-28T18:51:49Z`** as the next watermark. The reviewed upstream tip was `cae15982`.

Nine new comments included two already-posted replies from the fork account on #4258 and #5435. Three additional replies from the previous sweep fell into the overlap window. There were 23 issue cross-reference events and 12 commit references. There were no new closures, reopens or linked PRs. The [event inventory](evidence/sweep-summary.json) records their sources.

## Replies and verification

| Issue | Result | Evidence |
| --- | --- | --- |
| #1139 | comicchang's branch moved from the head in the new comment to `d4b738dd` on `0ff2c22ec`. Reviewed the two-commit delta and verified netproxy, settings and settingsapi packages, plugin `TestPluginNoProxyModes`, GUI `TestCoreScriptBudget` and a Linux `nogui` build. The checks ran against the author's branch tip with Go 1.26.8 and isolated settings on Linux. The actual VPN path was not tested. | [Reply](https://github.com/yetone/magpie/issues/1139#issuecomment-7244163572) · [Receipt](evidence/1139/readback.json) · [Checks](evidence/1139/checks.log) |
| #2301 | Correction to the previous sweep. #2301 is already in the inventory. Upstream Sessions lacks MiniMax Code enumeration and a matching parser even though Usage has a reader. The existing fork branch `1ce1eca8` covers `messages.jsonl`. The community handoff leaves the `ledger.jsonl`-only variant and pickup to the maintainer. Current-main build and behavior of that historical branch remain unverified. | [Reply](https://github.com/yetone/magpie/issues/2301#issuecomment-7244138610) · [Receipt](evidence/2301/readback.json) |
| #3392 | Correction to the previous sweep. The issue remains open. Upstream shipped request-side commits `c1cd20407` and `8ff20ada7` in v0.1.4972. The maintainer reported fixture and CI coverage. No updated live sample confirms whether either original status still occurs. #8011 tracks the separate unverified SSE `index` issue. | [Reply](https://github.com/yetone/magpie/issues/3392#issuecomment-7244138305) · [Receipt](evidence/3392/readback.json) |

All three replies were fetched again via `gh api`. Their bodies matched the submitted drafts byte for byte, and the receipts record SHA-256 and the current login `skygunner` (account ID `84759`). On the next overlap scan recognize their IDs as already handled.

## Other follow-up decisions

- #3254: `403323af7` covers switching and `284b22172` covers forgetting a running Claude account. The maintainer is already waiting for the opener's confirmation. Fresh sign-in replacement is tracked separately in #6602.
- #4258: the account's existing reply documents a Linux cross-process lost-update reproduction and asks for a maintainer decision on `null` recovery. #5435 already has an independent reproduction and a response explaining why subtracting allocations measured in a separate window misses bursts. Both discussions are awaiting feedback.
- #2207 and #5150: #8040 concerns Desktop checks. The two qq01-hub commits cited for #2207 mention it as a test failure and change other mechanisms. No competing #2207 fix arrived in this window.
- #3152: `cc6057db7` changes custom-tool number handling. The issue also discusses whole floats for strict integer fields, so the reference alone does not establish complete coverage. #2949's reference is about credits attribution. #3352's reference concerns rendering balance dates. #3358's reference is an adjacent plugin-side response check. None calls for changing the existing fork fixes this round.
- #2008, #3147, #3632, #3690, #3722, #3909, #4137, #4872 and #5239 received adjacent issue references. #8129 describes interrupted WebDAV uploads into the destination path, a separate write failure from the #4137 read-cap case. #8086 and #8090 describe neighboring `synctest` channel cases. #5239 is cited by other reports as test context rather than as their cause.
- #4144, #2785, #4945, #3655, #3331 and #2878 had no new comments. #3213 had only the previous sweep's own reply in the overlap. #4385 had no maintainer request.

Git HTTPS certificate verification failed. The sweep verified the incoming docs and inventory refs against GitHub API, used the API for the community source snapshot and used a head-checked GitHub API commit for the documentation. The original working tree had staged and unstaged changes on `fix/queue-model-rest-rebase` and was left outside this sweep's worktree.

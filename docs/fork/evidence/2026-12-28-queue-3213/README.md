# Model queue scope on 5xx, 2026-12-28

[Upstream issue #3213](https://github.com/yetone/magpie/issues/3213) ·
[Standalone commit](https://github.com/skygunner/magpie/commit/2fb077e5b2814bceb7140a7cf3c532831abec278)

The integration change is `52532e0f7` on `8415d089a`. The standalone change
is `2fb077e5b` on upstream `32465b5ab`. The routing edits match. Two test
calls use pointers for upstream's newer `servedCandidate` signature.
The standalone patch also applied cleanly to `5cd8c857b` and `5ac6a95b2`.
All 19 focused tests passed on each.

## Routing decision

The vendor's message must identify the model sent upstream. A matching
5xx queue refusal in the ordinary failure path counts against that model
on that account from the first response. A busy message also needs the
plan queue marker. The local id remains the key for backoff. Equal queue
messages on two healthy seats no longer cancel each other's rest.
A sibling answering leaves that rest in place. A response from the
queued model clears it.

Ordinary 5xx handling, group retry limits, rate limits, explicit overload
and full subscription windows keep their existing roles. Check both
`plainUnavailable` and `restAfterMarked` when reviewing upstream adoption.
Retire this patch after the five regression groups pass on upstream
without it and the group patience and window controls still pass.

## Verification

Linux, Go 1.26.12, `nogui`, isolated HOME and loopback test servers.
No external inference or production operations. The gateway package ran
in nine shards with the repository test runner. Counts are top-level
tests, with the same 26 skips for live clients, browser, platform,
non-loopback and timing cases in the primary comparisons.

| Source | Passed | Skipped | Failed | Seconds |
| --- | ---: | ---: | ---: | ---: |
| Integration baseline `8415d089a` | 8,005 | 26 | 0 | 173 |
| Integration fix `52532e0f7` | 8,010 | 26 | 0 | 186 |
| Upstream baseline `32465b5ab` | 8,072 | 26 | 2 | 202 |
| Standalone fix `2fb077e5b` | 8,077 | 26 | 2 | 207 |
| Standalone fix with Dash as sh | 8,078 | 26 | 1 | 204 |
| Standalone fix plus #3280 in a disposable copy | 8,079 | 26 | 0 | 201 |

The default test shell was Bash as sh. All pre-existing test names and
outcomes matched within each primary pair. Both upstream runs failed
`TestClaudeClientCacheAbsentUnchanged` and
`TestClaudeCodeEnvironmentInAUserTurnIsTheCallers`. With Dash only the
cache case failed, also reproduced by the two-test baseline control.
Applying [the separate test-only fix](https://github.com/skygunner/magpie/commit/aa5c3ddc38ed7ec5b188d6f7ab94b8174659db94)
to an archive of the standalone candidate resolved both cases under
Bash. No fixture changes are included in the standalone queue fix.

The final five `TestQueuedModel` groups failed on each unpatched base
and passed on each candidate. On both candidates, ten shuffled repetitions
passed 50/50 and a focused race run passed 19/19. In the alias test the
first request reached `efficient` and then `other` on one key. Only
`other` received the next request. In the three-account case the first
two seats kept their own model rests and the third answered.

Both Linux builds and Linux/Windows gateway vet checks passed.
All 32 active Go checks registered by the fork ran successfully, including
six in GUI, agent, routes and update. The two #10412 checks also passed
on the pinned v0.1.7744 tag and both candidates. The fork ledger,
production gate and deployment script suites passed 6, 8 and 86 tests.
The routing file is shared with whole-reply, recent-slow, peer-handoff
and first-token. Their behavior stays covered and the suspended 3791
and cooldown entries remain suspended.

This is an integration change only. Production stays at 0.1.7744-p4.
No release observation was started. A new release still needs immediate
acceptance and independent ten-minute observation.

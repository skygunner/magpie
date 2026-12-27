# Magpie 0.1.7744-p5 on docker1, 2026-12-28 AEST

The tested source is `101be4dfebcbccac6a230fe4cfa16829c14703ee` on the
v0.1.7744 line. Production previously ran `9c82aff2d`. This release
includes the [model queue correction](../2026-12-28-queue-3213/README.md)
and the [Claude fixture correction](../2026-12-28-claude-fixtures/README.md).
The P5 routing change is `d1fff2c23`. The ledger display is `0c995ed1e`,
with request detail assertions updated in `0be7829c9`.

## Decision and scope

Candidate clocks apply across callers. The first candidate keeps its
configured time. After one timeout without a deadline hint, an eligible
fallback receives 80% of its own wait. Further misses keep at least two
thirds, subject to the existing walk deadline. In the 50, 75 and 105 second
groups the fallback limits are 40/33.33, 60/50 and 84/70 seconds.
Streams time first content and buffered calls time a complete response.
The last candidate, cancellation, upload credit, provider diversity,
slow scoring, eligibility, explicit budgets and replay guards are unchanged.
The request list marks transferred attempts separately. Only a unique
visible final row can supply its final status.

An SDK timeout can be per read. Never assume a particular wall deadline from
the agent name. The observed Responses client has a 240 s LLM limit and a
10 s connect timeout, with no Magpie timeout hint configured. Its SDK
wrapper supports custom headers. A future separate experiment can send the
remaining wall time less a transport margin via `X-Magpie-Timeout-Ms`, bounded
by the caller's own deadline. The gateway consumes that header. No caller
settings, model selections or group clocks were changed in this release.

## Controlled comparison

A used the P4 ladder, B held the configured clock constant, C used the
P5 ladder. A temporary checkout of `5b9c635f7` selected a policy only
in the test harness. One request per scenario and policy went to a real
gateway handler and three local HTTP upstreams with a one-second member
clock. The first member stalled for four seconds unless canceled.
Times below are in milliseconds. A pass requires the expected response,
status 200 and a live caller. The deadline hint control used 3,100 ms.

| Scenario | Second / last delay | Caller cap | A | B | C |
| --- | --- | ---: | --- | --- | --- |
| Moderate | 730 / 750 | 2250 | timeout | pass | pass |
| Second stall | 2000 / 300 | 2200 | pass | timeout | pass |
| Long reply | 910 / 800 | 2350 | timeout | pass | timeout |
| Fast recovery | 180 / 100 | 2400 | pass | pass | pass |
| Stream | 730 / 750 | 2250 | timeout | pass | pass |
| Explicit hint | 730 / 300 | 3200 | pass | pass | pass |

A second comparison used a synthetic virtual clock, with 30,000 identical
inputs per policy within each profile. The numbers are successful requests
and mean attempts. Attempts proxy upstream work. They do not measure bills.

| Profile | A | B | C |
| --- | --- | --- | --- |
| Mixed | 27,883 / 1.534 | 27,808 / 1.437 | 27,888 / 1.478 |
| Slow replies | 25,658 / 1.946 | 26,119 / 1.657 | 25,947 / 1.774 |
| Frequent stalls | 21,005 / 2.367 | 20,003 / 2.091 | 20,628 / 2.219 |

The sweep used Python Random(1228), limits 34/50/60/75/105, caller caps
90/120/150/180/240/300 seconds and 3/4/6/10 candidates sampled uniformly.
Stall probabilities were .25/.12/.65 and lognormal median delays were
18/42/12 seconds, sigma .95. The final member could consume the remainder.
This models deadline tradeoffs, without admission load, correlation, costs
or real prompts. B handled long replies best and A handled frequent stalls
best. C reduced attempts relative to A in each profile, preserving more
recovery time than B in a stall. No policy won every case.

## Validation

- Full gateway suite on Go 1.26.12 with Bun available, 8,010 passed,
  26 environmental skips, zero failures in 181 s. Gateway files were
  unchanged through the build commit. The old wait policy failed the
  updated bounds test. The focused race run passed 32 tests.
- All 32 active Go ledger checks ran successfully. The two #10412 tests
  also passed on v0.1.7744. Linux and Windows gateway vet, Linux build,
  shell syntax and ShellCheck passed. Governance suites passed 6/8/86
  tests respectively.
- Initial request detail checks expected the old retry text in English
  and Chinese. After updating the expectations, Chromium and WebKit each
  passed 32 request and navigation checks plus 80 scroll cases. WebKit
  dependencies were supplied in a private directory.
- The isolated container matched the production configuration snapshot.
  The ABC group permission check and all three group clocks passed.
  Production used the same image, `sha256:5ed138885b24d603cb2dcb68c776898b97b11389f35d3ab2b6e85628e5018dea`.
  P4 stopped at 02:43:15. P5 started at 02:47:05 after the backup.
  An actual inference returned 200 at 02:47:33. The original receipt
  remains ACCEPTED at 02:47:34. The old container and backup were retained.


## Independent observation and live controls

All 11 HTTPS checks passed over 602.36 seconds, 02:47:45 to 02:57:47.
Container identity and image stayed fixed, with zero restarts and no OOM.
The [production record](../../production.json) binds the archive and
observation. Local release references point to the verified build.

The two 600-second windows end at P4 shutdown and start at P5 startup.
Counts below use completed gateway routes joined to usage by route id
and final status, after allowing 245 seconds for late outcomes.
This is an observational comparison with different traffic and upstream
conditions. A shutdown can also truncate the older window.

| Responses client | Calls | 200 | 499 | Candidate 504 | Affected | Recovered | Successful p95 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| P4 | 77 | 77 | 0 | 12 | 3 | 3 | 45.1 s |
| P5 | 57 | 55 | 2 | 15 | 6 | 4 | 74.3 s |

In P5, 44/44 fast-cheap and 11/13 general requests succeeded. No ultra
traffic was observed from that client. Other matched calls were 56/56
successful, only one on a group. The sample does not establish a broad
reliability gain. The two cancellations at 239.9 s each followed a chain
including four or more GLM-5.3-Flash variants. A provider switch does not
ensure model diversity. Investigate that separately before changing priority
or excluding candidates. Actual waits included 50/40/33.33 s and 75/60 s.
No production traffic was replayed.

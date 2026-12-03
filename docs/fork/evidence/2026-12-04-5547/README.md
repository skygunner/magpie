# v0.1.5547 production integration

Merged 617 upstream commits through `3f765fdb3079d6e340b803cc5abb31283713a863` into the production
fork. Resolved four conflicted paths. The direct OpenAI temperature fix
and Chat relay tool IDs remain, alongside upstream's StepFun and Ark
request fields and Mistral Responses caching. The existing first-timeout
rest and the new upstream limit of one recovery probe per model/account
work together. The Usage detail panel shares one fresh lookup between
quota model and attempt history, including when a saved route disappears.

The retained fixes are listed in [PATCHES.md](../../../../PATCHES.md).
Targeted Go regressions, slow-model race tests, Linux headless vet and
83 deployment transaction tests passed. Both browser engines passed all
44 final Usage and Routing checks. The wider browser run additionally
found the Japanese 420 px first-token chart overflow in both engines,
which reproduced on pristine v0.1.5547. The intermediate build's attempt
history failures passed after the final fix. The isolated docker1 image
passed version, health, native HTTPS and console authentication checks.

The affected Go packages' short-suite results were:

- `--- FAIL: TestClaudeCodeTemporaryAuthErrorIsAskedAgain (0.01s)`
- `FAIL	github.com/yetone/magpie/internal/gateway	911.374s`
- `--- FAIL: TestSessionReadsRoutes (0.00s)`
- `FAIL	github.com/yetone/magpie/internal/gui	89.295s`
- `--- FAIL: TestClaudeSignInRunsTheNewestClaudeCode (3.73s)`
- `--- FAIL: TestClaudeSignInSaysClaudeCodeIsTooOld (3.10s)`
- `FAIL	github.com/yetone/magpie/internal/provider	124.562s`

The gateway temporary-auth and two Claude Code sign-in failures reproduced on
pristine v0.1.5547. The console session-route failure also reproduced upstream; it passed on direct
rerun on both trees.

## Production switch

The first switch, 0.1.5547-p1, passed initial catalog and HTTPS
acceptance. Observation detected a live provider configuration change:
Raccoon was switched from Best in family to four explicit model picks,
leaving seven model IDs out of the caller's list. The plugin itself
still listed its 12 models. The strict final comparison rolled back
to 0.1.5295-p3. The restored image served the same updated catalog
and kept the live provider settings; the Docker Hub latest tag and
overview were restored before the retry. The second image used the
same tested source with its own version number and a fresh baseline.

The SHA-256-verified root-owned deployment script backed up and verified
the stopped production volume before switching the running container to
`0.1.5547-p2` from `7d134637694146520cf88ef8e24a3d6e8c958bbf`. The backup archive is
`/var/lib/magpie-deploy/0.1.5547-p2/volume.tgz`, and the previous container
is retained. The preflight scan found zero invalid usage log rows.

The standard transaction passed at 2026-12-03T20:17:52.906430+00:00 after
2761.182 seconds. The initial and final API
snapshots matched 184 models, 40 groups
and 35 providers exactly. All three script inference
probes returned HTTP 200. The workload recorded 214 HTTP 200, 5 HTTP 401, 2 HTTP 402, 1 HTTP 404, 15 HTTP 429, 4 HTTP 499, 1 HTTP 502, 2 HTTP 503, 2 HTTP 504, zero container
restarts and 0 protocol errors. The native HTTPS
certificate fingerprint matched on both ports; the workstation received
HTTP 200 and assistant content.

The Docker Hub version tag and latest both resolved to the running image,
`sha256:c7395699e7856c0c418fa84603530e0cb544a367520193d67b80c1608d08e811`. The public overview was verified.

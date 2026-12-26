# v0.1.5295 production integration

The source merges 498 upstream commits through v0.1.5295
(`b5c5bc2a990522f8d6ab2de26b172cf97bf913bb`). The five conflicts were in the Usage page, its
translations, Routing's trace file and two subsystem references. The merge
preserves the fork's Usage diagnostics and upstream's new usage labels
and Dim conversation mapping.

The carried fixes are listed in [PATCHES.md](../../../../PATCHES.md).
Two compatibility resolutions from the preceding candidate were retained.
Upstream's NVIDIA optional-field matching replaces the fork's matcher,
while safe removal and synchronized reasoning fields remain. Responses history
and gateway hooks now use the same status-capturing writer as other paths.
The Luna/Terra temperature regression was updated for the new upstream path
helper signature.

Go 1.26.8 passed the retained-patch regressions, HTTPS tests, direct rerun of
`TestSessionReadsRoutes`, the GUI core budget and vet with the headless
build tags. The short-suite summary follows.

- `--- FAIL: TestSessionReadsRoutes (0.00s)`
- `FAIL	github.com/yetone/magpie/internal/gui	85.738s`
- `--- FAIL: TestClaudeSignInRunsTheNewestClaudeCode (3.70s)`
- `--- FAIL: TestClaudeSignInSaysClaudeCodeIsTooOld (3.10s)`
- `FAIL	github.com/yetone/magpie/internal/provider	118.378s`

The short GUI run’s `TestSessionReadsRoutes` failure also occurred in the
short suite on pristine upstream. The test passed when run directly on both
trees. The two Claude Code sign-in failures also reproduced on pristine
upstream. Playwright reported 152 passes and four failures. The Japanese
420 px time-to-first-token chart subtest and its parent suite failed in
each engine and reproduced on pristine v0.1.5295. An isolated docker1
container passed the version, native HTTPS, console 401 and health checks
for each image that entered the production transaction. All 83 deployment-script tests passed.

## Production switch

The first transaction stopped in preflight. The shared usage log held one
unreadable 909-byte record with 552 NUL bytes. With the owner's approval,
the original log was backed up byte for byte in the private Docker volume
`magpie-usage-backup-magpie-5295.wjPATpki`. The backup has
219,203,838 bytes and SHA-256
`53625a379e8cd070ddda3df44d0067802c4da03bc6332228f2895e9711c3e3a6`. The repaired file preserved every byte
except the identified record. The old service returned HTTP 200 with
assistant content over verified HTTPS after the repair.

The p2 transaction matched the initial API snapshot and passed two real
inference probes, then rolled back after 6 of 41 usage rows returned 5xx.
Four were Raccoon first-token timeouts and two were Devin's model-unavailable
reply for swe-2-flash. Both failure types recurred on the restored production
version. The previous Docker Hub latest tag and overview were restored
and verified before retrying from the same tested source.

The unchanged root-owned deployment script, verified at SHA-256
`08136ac87a53688d678589e078a8d170254d621ad5ac5fa9d948eae439dfd93d`,
deployed `0.1.5295-p3` from `519a40c72b3d51d4dd8f8833f5312ab0df5b06f1`.
The production image is `sha256:6e725ccd2c0ad5e0264667f7523924db9bf4edfd3112910414ce7c663a49fabe`. The transaction
retained the previous container and verified backup archive
`/var/lib/magpie-deploy/0.1.5295-p3/volume.tgz`.

The owner accepted the removal of `devin/swe-2-flash` from the
caller-visible catalog and authorized ending observation at 13:23:24 UTC
on December 1, about 23 minutes after initial acceptance. Only the observer
process was stopped. The production container kept its ID and stayed healthy
with zero restarts and no OOM. The script did not emit a PASSED result for
the standard 46-minute observation.

Initial acceptance matched 223 models, 43 groups and 35 providers. The
independent comparison after the observer stopped found 222
models, 43 groups and 35 providers,
with the approved removal as the only difference. Both script probes and
the final workstation HTTPS inference returned HTTP 200 with assistant
content. The sample at 1382.2 seconds recorded 38 HTTP 200, 1 HTTP 402, 5 HTTP 499, 6 HTTP 504
and 0 protocol errors. The six 504s were
first-token timeouts, five on Raccoon and one on OpenCode Zen. The public
Docker Hub version tag, latest and overview were verified.

# v0.1.5066 production integration

The source integrates 139 upstream commits through v0.1.5066
(`6454694fa6cb2cfe026c864a7da24ec5ca610423`) into the 0.1.4984-p1
production line. The docker1 build used source tree `38525b4d1574d8ed06e0420f28b95a582dc28100`.
The published source commit `1dd02b62197a107ae1638661b103e60d5f9b6d5a` has the
same tree and parents. Only Git author and committer metadata changed to
meet GitHub email privacy protection. The two conflicted files
were subsystem references. Their resolutions preserve the fork's
first-timeout rest and Raccoon alias fix alongside upstream's per-provider
first-token deadline and the other upstream changes to both references.

The carried behavior is listed in [PATCHES.md](../../../../PATCHES.md).
Go tests covered structured-format fallback (#3035), NVIDIA alias repair
(#3635), parameter (#3636) and complete-tool-list (#3794) fallback, protocol
diagnostics (#3948), Raccoon replay (#7668), original Chat relay tool IDs
(#7864), OpenAI reasoning temperature (#7867), Raccoon GLM Flash JSON
Schema routing (#8028), patched update versions and the slow-start ladder.
The pristine tag failed the corresponding Go fork assertions. With the
#8028 filter disabled in an overlay, its candidate-selection test failed.
The selected checks passed on the candidate with Go 1.26.8, including the
provider and group first-token deadline behavior and the native HTTPS tests.
Gateway race checks, the GUI core size budget, headless Linux vet, and 83
deployment transaction tests passed. The isolated docker1 container
reported 0.1.5066-p1 and passed native HTTPS and health checks.

Chromium and WebKit passed 152 of 156 checks, including the fork's Usage
attempt-chain (#3623), selected-routing-story navigation (#3624) and
interrupted wheel (#4385). The Japanese 420 px time-to-first-token chart
had 4 px of horizontal overflow in Chromium and 5 px in WebKit. Those two
subtests and their parent suites failed identically on pristine v0.1.5066.

The short update, usage and library packages passed. The short console
suite failed `TestSessionReadsRoutes`, which passed on both trees when
run directly. Two workstation-dependent Claude Code sign-in tests
failed in the provider suite and also failed individually on pristine
upstream (`TestClaudeSignInRunsTheNewestClaudeCode` and
`TestClaudeSignInSaysClaudeCodeIsTooOld`).
The first gateway package run reached Go's ten-minute package timeout.
Its standalone short suite finished in 806.214 seconds with Go 1.26.8
and the image's nogui,grpcnotrace build tags, with all checks passing.

## First production attempt, 0.1.5066-p1

The owner authorized reuse of the SHA-256-verified, root-owned deployment
entry. The transaction saved and verified the old volume archive before
starting the new container. It accepted the candidate at 03:14:01 UTC on
November 29. Its authenticated model, group and provider snapshots matched
the pre-switch baseline of 220 models, 43 groups and 35 providers.

The workstation confirmed the existing client endpoint,
https://docker1.home.arpa:3425/v1, with hostname and CA verification.
Real inference returned HTTP 200 and nonempty content. The CA fingerprint
matched the pre-switch value and the HTTPS console returned its expected
unauthenticated 401. The workstation caller separately saw 222 model IDs
after cutover. Its list included the complete 220-ID acceptance set and
two additional OpenAI IDs.

Production container 488ce6cae99796c4361fe438a1276757441b06a438cf63bde85051153717d74e
ran image `sha256:007a68c59bd498f4bc51509963b7c047d685f5e79fae9afb562665479552cbd2`.
Public manifest readback for bigshort/magpie-patched:0.1.5066-p1 and :latest
matched that digest. The public Docker Hub overview matched the released
source and its patch ledger on readback.

The first attempt ran for 46 minutes, with its three deployment-script
probes returning HTTP 200. The last health sample recorded 1,038 HTTP 200s,
two 504s marked as first-token timeouts, zero restarts and zero protocol
errors. Final strict snapshot comparison found two newly visible OpenAI
model IDs, gpt-6.2-astra-healthcare and gpt-6.2-sol-healthcare.

The transaction restarted the exact previous 0.1.4984-p1 container. Its
snapshot parity check still compared against the earlier 220-ID set and
reported FAILED_ROLLBACK with final_snapshot_changed. Independent HTTPS
verification found the previous version healthy and a real inference
returned HTTP 200 with nonempty content. Its authenticated snapshot now
matched the candidate's final 222-model, 43-group and 35-provider snapshot
exactly, including both extra model IDs. The Docker Hub latest tag and
overview were restored and verified against the running 0.1.4984-p1.
The first candidate was never promoted to production/stable.

## Production retry, 0.1.5066-p2

The retry was built from the same tested source tree, using the published
source commit and a new version string. The immutable deployment script
was reused at the same SHA-256 with its original comparison rules. Its
current pre-switch baseline and acceptance snapshot both contained 222
models, 43 groups and 35 providers. Initial acceptance completed at
04:06:51 UTC on November 29. The workstation also verified the native
HTTPS gateway, matching CA, HTTP 200 real inference with nonempty content,
and the expected authenticated model list.

The live image ID and public Docker Hub manifests for 0.1.5066-p2 and
latest matched `sha256:14a96699b8e872d130db3c4e74c510eefaa3098131d2c065b497fdea6dcd55e9`.
The Docker Hub overview was read back and matched this release.

The transaction returned PASSED after 2760.982 seconds at 04:52:52 UTC
(14:52:52 Brisbane time). Final authentication snapshots had zero
differences against baseline. All three deployment inference probes
returned HTTP 200. The usage log recorded 344 HTTP 200s, and the
transaction observed zero restarts, 5xx and protocol errors. Docker
still reported the same healthy container and image on readback.
The production volume archive and the previous container remain
available for recovery.

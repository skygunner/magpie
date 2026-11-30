31726ec2c67a90608b6272d744d6beafde8a33f1
d165cca2acba98aa26ce278cd03c38e12dda3dd0
gui: isolate the lane limit test from another gateway (#5150)

Reapply fork commit 19db050a99feb0bb131f0dc7f8d497f09a3aacb9 onto upstream d165cca2acba98aa26ce278cd03c38e12dda3dd0. The test uses a local 404 owner; production owner fallback remains unchanged.

With the isolation removed, TestLaneLimitRoutesIsolatedFromOwner failed with lanes 200 containing fixture-owner busy 3. Restored, TestLaneLimitRoutes, TestLaneLimitRoutesIsolatedFromOwner and TestLanesShowRemoteOwner pass with nogui, including -race. TestRPMSave and TestAtOnceSave pass; go vet -tags nogui ./internal/gui, gofmt -l on changed files and git diff --check pass. Go 1.27.4, sandbox HOME, existing shared Go caches. Full suite and cross-platform checks reserved for integration.


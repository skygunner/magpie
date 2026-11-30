dee642e7a1fc52baf9227c4c10197989b2a0ccea
d165cca2acba98aa26ce278cd03c38e12dda3dd0
routing: an account with another credit pool left is not spent (#2878)

Port community head joei4cm/magpie 79f50f6e98dbede32aafeeca62eb32c886a0ad9a onto d165cca2a: 9194a47f ports vincent commit 6efc6c1e8 and 79f50f6e adds dedicated-package tests. Documentation hunks do not apply and are not included.

Tests on d165cca2a:
- RED: both provider tests report 100% instead of 44.4% or 34.84%; both gateway tests route to the other key first.
- GREEN: go test -tags nogui ./internal/provider -run CreditsPool\|DedicatedPackage -count=1
- GREEN: go test -tags nogui ./internal/gateway -run ^TestGroupTriesAQoderAccountOnIts -count=1
  Both GREEN runs use the base gateway/tool_loop.go.
- gofmt and git diff --check pass.

The current plugin output and production account usage path were inspected; no real Qoder account was exercised.

Co-authored-by: joei4cm <{{EMAIL_mtdn4cm6}}>


c73583bc0af1c42aec1b595c3278f85a1eea1199
d165cca2acba98aa26ce278cd03c38e12dda3dd0
gateway: an empty write_stdin wait is not a repeated tool loop (#3655)

Port doskoi/magpie 1f92921f6ed0c67b4aadc3b952a349a05b8636c8 onto d165cca2a. Preserve the current guard description when resolving the comment conflict.

Tests on d165cca2a:
- RED: new pending-wait tests fail for empty polls, string handles and wrapped tool names; protocol tests stop before reaching the vendor.
- GREEN: go test -tags nogui ./internal/gateway -run ^TestToolLoop -count=1 (with provider/routing.go at the base revision).
- gofmt and git diff --check pass.

No real Codex Desktop, Windows or macOS runtime test.

Co-authored-by: skygunner <84759+skygunner@users.noreply.github.com>
Co-authored-by: sisyphus-dev-ai <238992291+sisyphus-dev-ai@users.noreply.github.com>



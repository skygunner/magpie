Base: f6c88647169f02a687fff2b01563f269ad028f75 (upstream yetone/magpie main, checked 2026-12-02 via GitHub API)
Original branch before update: f572e15d5fb288df3a2db71d0d8dabbaad972144 (fix/5341-connectex-keeps-last-quota, still on fork remote; not absorbed upstream)

Why the original patch no longer applied: quota_last.go's `passing` regexp changed from
regexp.MustCompile to lazyre.New with added alternations. Minimal adaptation: added the
`connectex:.*actively refused it` alternative into the existing lazyre.New pattern,
preserving the original behavior and wording; test file carried over verbatim.

Results:
- RED (patch stashed, base f6c886471): TestKeepLastAfterWindowsConnectionRefused FAIL:
  "connection failure lost the last reading" with Error set to "couldn't reach chatgpt.com
  for the usage read: dial tcp 127.0.0.1:1: connectex: No connection could be made because
  the target machine actively refused it." (matches the reported symptom).
- GREEN (patch applied): TestKeepLastAfterWindowsConnectionRefused +
  TestQuotaDeferredReadIsNotFailure + TestCodexUsageSaysWhy + TestQuotaLastKeeps etc:
  `go test -run 'TestKeepLast|TestQuota|TestCodex' -count=1 -race` -> ok 43.973s.
- gofmt -l on both changed files: no output.
- go vet ./internal/provider/: clean.
- CGO_ENABLED=0 go build -tags nogui: BUILD-OK (binary saved as magpie-nogui, removed after check).

Pre-existing unrelated failures on the CLEAN unpatched base f6c886471 (full
`go test ./internal/provider/ -count=1`, 118s, run once):
- TestClaudeSignInRunsTheNewestClaudeCode: "Couldn't log in: That code wasn't accepted..."
- TestClaudeSignInSaysClaudeCodeIsTooOld: same class.
Reproduced on the stashed (clean) base, so they are not caused by this fix; recorded, not fixed.

Tooling note: default GOCACHE (~/.cache/go-build -> /mnt/ssassd/cache/go-build) is broken
(target missing); used /tmp/magpie-followup.dLXPF2VT/go-cache instead. Global config untouched.
git fetch over https failed with local SSL "unable to get local issuer certificate";
remote heads verified through the GitHub API instead.

New head: 322292aebd046a7ee1f6b121965f3a55f179968c, pushed (forced update under exact lease
f572e15d5fb288df3a2db71d0d8dabbaad972144) to skygunner/magpie fix/5341-connectex-keeps-last-quota;
remote head read back via GitHub API: 322292aebd046a7ee1f6b121965f3a55f179968c.

Push detail: global GIT_SSL_CAINFO points at a docker1-only CA that breaks github.com
TLS; the push used a per-invocation env override (GIT_SSL_CAINFO=/etc/ssl/certs/
ca-certificates.crt, verified against the real github.com chain) without changing any
global config. The nogui test binary was deleted after the check (evidence dir kept small).

Comment 7323340485: verbatim match (GitHub appends a trailing newline; jq readback diff shows only that), author skygunner (id 84759), sha256 of read-back body: 1396098b6b09fa941ef05d850b05475da010e95348924c512bec0b1b6c308bbb

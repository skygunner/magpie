# fix/5069-desktop-test-windows-skip necessity check on upstream main 62408e75

Date: 2026-12-02. Upstream: yetone/magpie, checked out at `62408e7520c3b9bf8a193aa69ff3e5041db1d75d`
("gateway tests: the Desktop subagent zero-allocation check runs in a process of its own (#2699)").
Note: current upstream `main` has moved one commit ahead to `6b6292a0` (providers/Vercel AI Gateway,
#8377); `62408e75` is its direct parent and was the requested pin. The fork patch head is
`3c733e358211cdfab60b58f9e2be2250c5fa31a0` (base d257a524, only change: a
`runtime.GOOS == "windows"` skip at the top of `TestDesktopHandlerNeedsItsEntryAndProgram`).

## Compile evidence (Linux host, go1.26.8, GOCACHE=/tmp/magpie-followup.17838/go-cache)

From clean upstream 62408e75, no patch applied (`red-green.txt` in this directory):

- `GOOS=windows go vet ./internal/agent/` — exit 0.
- `GOOS=windows go test -c ./internal/agent/ -o /dev/null` — full Windows test binary builds, so
  `TestDesktopHandlerNeedsItsEntryAndProgram` is compiled into the Windows test binary.
- `go vet ./internal/agent/` (linux) — exit 0.

So the test exists and compiles on Windows; it is not compiled out.

## Does the test actually fail on Windows?

Static path analysis of the code the test exercises:

- `desktopHandler` (internal/agent/lody.go:317) has no build tag — it is compiled for every GOOS.
  It does pure stdlib work: string parsing of `[Desktop Entry]` / `Exec=`, `filepath.Join`,
  `os.ReadFile`, `filepath.IsAbs`. Nothing is Linux-specific or cgo-dependent.
- The test calls `desktopHandler(name, dirs)` directly with `t.TempDir()` paths and does its own
  fixture writing with `os.WriteFile`. It never invokes xdg-mime, xdg-open, or any external tool.
- `applink_other.go` (`!windows && !(darwin && cgo)`) only holds `systemLinkHandler` (the xdg-mime
  query). `applink_windows.go` holds the registry-based `systemLinkHandler`. The test overrides
  `linkHandler` with a closure that returns `desktopHandler(...)` and calls `OpenAppLink`
  (internal/agent/applink.go, no build tag), so the Windows registry code is never reached.
- `gone(exe)` (applink.go) is `os.Stat`-based, platform-neutral. `CindyLink` (cindy.go) is a URL
  builder, platform-neutral.
- `entryPaths` uses `filepath.Join`, so on Windows the `vendor-cindy.desktop` case looks for
  `vendor\cindy.desktop` under the temp `applications` dir. The fixture wrote the same file via
  `os.MkdirAll`/`os.WriteFile` with `rel = "vendor/cindy.desktop"`; forward and backslash forms
  address the same file on Windows, so the path forms reconcile.
- The `#!/bin/sh` content of `Cindy.AppImage` is never executed; only its path is compared.

## Conclusion

**The patch appears unnecessary.** On Windows the test compiles and every code path it exercises
is platform-neutral stdlib behavior over temp directories; the expected outcome (found=true,
exe=prog, or the fallback `dirs[0]/applications/<name>` path) does not depend on XDG or the
registry. There is no plausible red state on Windows from code inspection, and there is no
Windows runner available here to prove it dynamically (no wine on this host; CI Windows runs
compile-only per the fork's own commit message). The patch's stated rationale ("Windows lookup is
registry-based") is wrong for this test — the registry path is only in `systemLinkHandler`, which
the test stubs out.

If the fork's CI ever runs the Windows test binary (not just `go test -c`), the empirical risk is
low but nonzero (e.g. `filepath.Clean` differences in the exact `exe == prog` string compare —
`filepath.Join` on the tempdir path could differ in separators, though `t.TempDir()` and the
fixture both build `prog` with `filepath.Join`, so both sides use the same separator style and the
comparison should hold).

Recommendation: the branch can be dropped as patch-equivalent-to-no-op unless someone can show a
real Windows `go test` failure; do not spend an issue reply on it either way.

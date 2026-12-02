# 5069 desktop-handler Windows skip — re-analysis (2026-12-02)

Main analysis (correction to the subagent's "skip unnecessary" conclusion):

- `desktopArgs` (internal/agent/lody.go, current upstream main 6b6292a0 and every base checked) treats a backslash inside a quoted Exec value as an escape: `case quoted && c == '\\' && i+1 < len(line): i++; arg.WriteByte(line[i])` drops the backslash. A quoted Windows path `"C:\Users\...\Cindy.AppImage" %U` therefore arrives at `desktopHandler` as `C:Users...` — not absolute — so `proc.LookPath` is tried and fails, and the handler returns `("", false, nil)`. This is exactly the reported red on real Windows in #5069 (issue body shows the failed first assertion), and the fixture writes an AppImage path that on Windows contains backslashes.
- The test is compiled into the Windows test binary (GOOS=windows go test -c succeeds), so the skip does have an effect on a real Windows runner even though CI only compiles.
- Upstream main still contains the quoted-backslash escape handling; desktop_handler_test.go is unchanged since our base d257a524. The fork fix (skip on Windows, head 3c733e35) is still necessary and still applies.
- The upstream commit c223e90c (Claude model id/alias work) that referenced #5069 in its message does not touch the desktop handler test or desktopArgs quoting; it mentions #5069 only as a Windows-CI aside ("TestDesktopExec and TestDesktopHandlerNeedsItsEntryAndProgram, red the same on origin/main 5bcdf706d there (#5069, #6068)"). That upstream author's own run also shows the test red on Windows on current upstream — independently confirming the skip's necessity.

Disagreement with subagent conclusion: the subagent's static walk-through missed the quoted-backslash escape in desktopArgs. With that branch accounted for, there is a determinable red state on Windows.

Verification limits: no real Windows runner in this environment; conclusion is from static code-path analysis plus the upstream author's own Windows CI note in commit c223e90c.

No action this round: branch fix/5069-desktop-test-windows-skip (head 3c733e35) still applies cleanly to the unchanged test file; no new comments on the issue after ours.

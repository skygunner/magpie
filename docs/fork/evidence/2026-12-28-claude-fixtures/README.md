# Claude shell fixture review, 2026-12-28

[Upstream issue #3280](https://github.com/yetone/magpie/issues/3280) and
[standalone fix](https://github.com/skygunner/magpie/commit/aa5c3ddc38ed7ec5b188d6f7ab94b8174659db94).

The original task was based on P3. Only the changes to the tests were picked
onto the newer integration branch. Commits 044b1a563 and 690f2bb86 import the
fixture changes. Commit 68379eb50 limits the environment override to a
subtest, validates one logged JSON request with its complete instruction
text and cache mark, and retains both leading newlines of the workdir note.
The independent upstream patch includes the cache assertion needed on main.
No production code, deployment, OCR settings or dependency changes.

## Verification

Linux, Go 1.26.12, nogui, isolated HOME, pinned caches and loopback only.
A temporary read-only mount selected Bash 5.3.20 as sh, Bash with
`BASHOPTS=xpg_echo`, or Dash 0.5.13.5. The installed system shell was unchanged.

| Source | Gateway package (pass / skip / fail) | Tests from the 13 affected files in each of Dash and Bash xpg_echo |
| --- | --- | --- |
| 68379eb50 on 3ed39d58e | 8,005 / 26 / 0, 179 s | 84 / 84 |
| aa5c3ddc3 on 8120f319e | 8,073 / 26 / 0, 210 s | 85 / 85 |

The package runs used the repository sharding script with nine workers,
plain Bash and no race instrumentation. Both had the same 26 skips, including
live clients, browser, platform, LAN and timing checks.
The cache, workdir, tap and drawing heap cases passed three times under
each shell for both commits. The cache and workdir tests also passed under
`-race` on both. Linux and Windows `go vet -tags nogui ./internal/gateway`
passed. Windows was cross-checked only. No macOS or Windows runtime run.
The gateway counts exclude other packages.

Before the change, main failed both prompt tests under default Bash and
the cache test under xpg_echo and Dash. The integration base failed the workdir
test under default Bash and the cache test under xpg_echo and Dash.
Restoring the old echo writes in isolation with the new assertions caused
both tests to fail under xpg_echo.

The earlier unisolated xpg_echo gateway run also logged a drawing heap
failure alongside the installed Claude executable path failure. Neither
reproduced in these fresh isolated runs. The heap failure's original cause
remains unconfirmed.

The integration imgmask package still had 20 passes, 1 skip and 2 failures
with the installed Tesseract reader (`TestMaskShortValueRealReaders` and
`TestMaskRealScreenshot`). The package matches v0.1.7744. No masking behavior
or expected output was changed.

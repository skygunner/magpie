# 2026-12-30 · 0.1.7994-p3 storage migration

Previous build 0.1.7994-p2 at 863297ca99ca0b9c993eea1d3f2d8b817a5d4f0d.
Build 75135dbea85f4eaa6ac71c042039a83629340b3d used
sha256:d4038cfeb70ac57707500ea73360ce225d62b1769e2cb29bc22ca6dcc11a5c5c.
The same upstream v0.1.7994 at a708800eb54b741f1a3dc5c70070e98cd9363e74
is an ancestor. Zero additional and zero missing upstream commits since p2.
Only deployment, tests, documentation and registry changed.
See [the release review](../2026-12-30-0.1.7994-p2/README.md) for
the application regressions and outstanding baseline failures.

## Scope and controls

The prior full gzip backup and containers remain on docker1. Removed 797
old Bun cache entries and one obsolete 1.4.2 cache binary (217,687,878 bytes)
listed in the prior backup. The nonroot dry run and actual counts matched.
Kept current 1.5.0 and previous 1.4.5, accounts and conversations.

The isolated Kiri mount rehearsal read a sentinel through the nested bind.
The candidate passed isolated checks against 192 models, 42 providers,
53 groups, group clocks and caller access. Removed the disposable containers
and volumes. All 35 registered Go checks and 104 Python tests passed,
including 90 transaction tests. Shell syntax, ShellCheck and forkctl passed.

The reviewed entry used --accept-only --no-rollback and the one-time
--split-archive. After stopping the writer it moved request-archive by
same-filesystem rename and mounted it read-write at its original container
path. Directory identity and mode 0700 were preserved. Immediately after
switch, all 14,378 readable pre-switch JSON files matched on inode, size
and modification time. The external directory received 174 new files by
the end of checks. No request bodies were examined.

## Backup and acceptance

The main volume measured 3,984,265,216 bytes after the switch. The separate
archive measured 1,099,804,672 bytes. The zstd backup was 1,386,018,934 bytes.
A second tar -tf pass confirmed 68,504 entries, core settings, provider and
caller configuration, and zero request-archive entries. Future upgrades
preserve this mount. [Recovery notes](../../README.md) cover the two paths.
No independent archive backup was configured.

On December 29 UTC the prior container stopped at 16:16:59.887 and the new
one started at 16:17:12.757, a 12.87 second gap versus 211.30 seconds for p2.
Writing the archive took 8.58 seconds. Healthy HTTPS was confirmed by
16:17:23. Real inference returned HTTP 200 at 16:17:41. The original
ACCEPTED receipt is unchanged. Independent observation passed 11 samples
over 602.284 seconds with no restart or OOM. No panic, fatal or protocol
error was seen in the log scan. Through 16:28:02 UTC, 170 linked routes
completed with 200 and three with 499. No linked route ended with 5xx.

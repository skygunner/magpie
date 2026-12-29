# 2026-12-30 · v0.1.7994 integration

Tag v0.1.7994 resolves to a708800eb54b741f1a3dc5c70070e98cd9363e74.
Merge 9a8e2183a adds 184 upstream commits over nightly a9c6e3479.
For both builds git merge-base --is-ancestor passed and
git rev-list --count v0.1.7994 --not BUILD returned 0.

The previous release was 0.1.7906-p1 at 408f26d0ab5ef56eab0f87104fad53ea82f7b305.
After migration to Kiri the image was
sha256:88a6899d38ff378e3571c89206122de30e8f7a9b2932ecad3e9061d4982551cc.
All nine ordered rootfs layer digests matched the config referenced by
the Docker receipt manifest. The deployment now permits the specific
magpie_net bridge and passes the observed network to create. Its test
failed before the change and passed after it.

## Review

[The registry](../../../../patches.yaml) records individual decisions and checks.
Keep 22 active and nine other dispositions. Checked recent PRs, issues,
source and tests including seven mappings in check_contributions.py v0.1.7994.
The upstream README reserves PRs for maintainers. No upstream submission.

| Area | Decision and conflicts |
| --- | --- |
| #3788, #11734 | Retain whole-reply and upload/queue deadlines. Preserve both budget and upstream pastHolding stops in continuation. |
| #9639, #11735, first-token | Keep same-priority pacing, path isolation, first-token backoff and alternate provider handoff. Preserve free-token priority. |
| #2670, NVIDIA, parameters, tool limit, Raccoon | Keep scoped tools/reasoning retry, optional parameter, tool count and schema/relay handling. Retain upstream side-call and bounded decoding work. |
| #3948 | Keep HTTP status separate from protocol outcome. Combine header capture and upstream under(). |
| #3213 | Keep model queue handling together with the upstream tooLongToHold exclusion. |
| #10079, navigation, wheel | Keep speed, outcome, routing navigation and scroll restoration. Use upstream led-failed selector and preserve scroll clearance documentation. |
| Version, #3280, fixtures | Retain patch ordering and shell fixtures. No equivalent replacement established. |
| docker1, governance | Preserve transaction and provenance checks with the actual network. |
| #10412 | TestLateInvalidPromptKeepsCode and TestPolicyRefusalShapes passed on the tag and candidate. Keep absorbed. |

## Builds and tests

- 0.1.7994-p1 at 57c354970816b6d7b228bfce84238fed98a59007,
  sha256:992c7bf189581b437ebcf41c9770cc3cd3f7f05350f818b63108500c811a69da.
  Kiri creates the volume directory on first mount. After an isolated copy
  failed, a network-disabled version command initialized a fresh volume.
  Preflight passed. No production switch. The new writer test found a stale exception.
- 0.1.7994-p2 at 863297ca99ca0b9c993eea1d3f2d8b817a5d4f0d,
  sha256:97977cd04d6aaca81e1d42862b4e93f7469b6e11903cdf707b69d79aaa11efd4.
  Only test and registry files changed. Dropped the exception for
  conversationWriter which inherits WriteHeader. Retained the under()
  interface assertion. Both isolated checks matched 192 models, 42 providers,
  53 groups, three group clocks and the allowlist. Test containers and volumes removed.
- Old build and p1 passed the previous 34 Go checks. P2 passed all 35.
  Focused gateway and routes race checks passed. Shell syntax, ShellCheck,
  forkctl check and 101 Python governance and deployment tests passed.
- go test -short -tags nogui -count=1 -timeout 12m ./... timed out in gateway.
  Eight Go 1.27.5 shards had 8351 passes, 27 optional skips and 13 failures.
  Twelve reproduced on the tag. All 13 passed on p2 with Go 1.26.12,
  including the corrected writer guard. With Go 1.26.12, umask 022 and
  the missing Node CA override unset, 167 other packages passed including
  GUI and plugins. All 23 failing cases across agent, cli, imgmask, library,
  proc and provider reproduced upstream. They cover local tool discovery,
  WSL, git, process handling, OCR and OpenCode fixtures. The full suite remains red.
- Registered browser files with BASE_REF=v0.1.7994 reported 198 passes
  and two failures. Chromium focus passed in both languages on serial retry.
  WebKit initially lacked runtime libraries. Retested with the cached browser.
  WebKit passed 40/40 late-wheel and 37/40 unheard-wheel cases. The old
  production build passed 38/40 unheard. The first-open Usage page at 420px
  can jump from 89 to 59 pixels. Three interleaved runs of the English
  and Chinese cases reproduced this in 4/6 old, 5/6 upstream and 3/6 p2.
  This remains an open baseline limitation. No test assertion was relaxed.

## Production

The old container stopped at 15:57:28 UTC on December 29. The 1,883,550,641
byte gzip archive took 189 seconds to write. The new container started at
16:00:59 UTC, 211 seconds after stop. Kept the old container and backup.
Immediate acceptance passed, including real inference HTTP 200 and no
protocol errors. The 17 early 429 attempts belonged to five successful
requests. Independent observation passed 11 samples over 602.269 seconds.
Through 16:11:48, matched routes ended with 230 successes, two client
cancellations and one invalid request. One 504 attempt had no final record
at that cutoff. No panic, fatal or protocol error in the log scan.
The [production evidence](../../production.json) was recorded separately from the build.

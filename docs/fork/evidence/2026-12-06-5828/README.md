# Magpie 0.1.5828-p1

The integration took 482 commits from [upstream v0.1.5828](https://github.com/yetone/magpie/releases/tag/v0.1.5828) over production 0.1.5547-p2. The [image source](https://github.com/skygunner/magpie/commit/05d1065f0a4b89f4a97353ddc04060be4aa63305) keeps the first-timeout cooldown, Raccoon handling, OpenAI reasoning compatibility, and Usage diagnostics. Upstream call-ID cleanup replaces the fork's Chat-only cleanup. Upstream plugin shape failover, account suspension, and the last-candidate retry on a fresh connection are included.

Targeted gateway regressions, 83 deployment tests, 140 Chromium and WebKit browser cases, the Linux container build, and isolated health and native HTTPS tests passed. In the broader Go suite, a Go 1.26.8 comparison reproduced the same three Claude Code failures on upstream and the candidate. The JSON, file mode, and standalone stream tests that had issues in the original workstation run passed on Go 1.26.8 with umask 022. The queued-stream keepalive and session discovery tests failed in the broader candidate run and passed on both trees in two focused runs each. Session discovery also failed in the broader upstream run.

## Production switch

The root-owned script was verified by SHA-256 on docker1. It verified the stopped-volume backup in `/var/lib/magpie-deploy/0.1.5828-p1/volume.tgz` and retained the previous container. The accepted image was built on docker1 from the exact source tree and passed isolated HTTPS verification before the switch.

The transaction passed at 2026-12-06T11:11:45Z after 2761.168 seconds. The final API comparison was empty. The catalog had 187 models, 40 groups, and 35 providers. All three script inference probes returned HTTP 200. Usage recorded 259 HTTP 200, two 401, three 404, one 429, and two 499 responses. The container finished healthy with no restart, OOM, 5xx, or protocol error. The workstation verified the HTTPS certificate.

Docker Hub's version tag and `latest` both resolve to the running image, `sha256:0c990b0e97b46ec270723ec4126082bfa9d01c85d80c6a8f539675b0c5b66e0b`. The public overview matches the checked-in text. The `production/stable` branch and `deployed/0.1.5828-p1` tag point to the image source.

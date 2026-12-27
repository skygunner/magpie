# 0.1.7744-p2 on docker1, 2026-12-27

Local branch fix/nonstream-failover-1227, build commit 9a6d901d625ec5f691a39f95d8e2b3b145d4b981
based on 44418cb5d (v0.1.7744 plus p1 fixes and evidence).
The Dockerfile used golang:1.26-alpine (Go 1.26.12 linux/amd64).
The previous image was b0942b7521a8. The isolated and deployed image was
sha256:5561a5ca9ccffca3b9fb222e63fcd1581eb1331dd9fdaa0db248ed29a1fe8964.

The unchanged deployment entry passed 86 tests, bash syntax and ShellCheck.
The new Trident judge at 3206d46 passed 11 transport tests. Its real Python
client and the new Go gateway handler built from the Docker build source
passed five network-isolated TLS scenarios with synthetic upstreams.
Both transports worked directly and on failover (1 s test limit, 3.75 s
total). A partial stream timed out without a second vote or retry.

The first isolated group edit check lacked Docker access inside the test
namespace. The parent passed the existing web login via stdin on retry.
The fresh isolated copy matched all 200 models, 42 providers and 54 groups.
The group update and readback passed. Both test volumes were retired.

Unit magpie7744-3LcfQAt1Ld ran with --accept-only --no-rollback.
The stopped volume backup and old container were retained. Real inference
returned HTTP 200. The receipt at 07:11:26 UTC was ACCEPTED, acceptance_only.
No extended PASSED promotion. The general group now uses nonStreamTimeout
50 and firstToken 34. Its membership, order and rules were preserved.
The independent health check from 07:11:38 to 07:21:39 UTC had 11/11
healthy samples, same container and image, zero restarts, no OOM and HTTPS
200. This is service health, not a guarantee that every request succeeded.

The local Trident service restarted idle. A synthetic formatting check
against the live general group passed via SSE (11.59 s) and JSON (6.10 s),
both on GLM-5.3-Flash. No historical job was replayed. The leaderboard and
all six review files matched their previous SHA-256 values.

Two production smart-split requests starting during observation hit the
new deadline in nested routing. One finished HTTP 200 in 169.459 s after
three timeouts and two credit errors. The second was canceled by the
client at 239.933 s after four timeouts. A per-candidate limit does not
reserve a final attempt within an arbitrary client deadline. Four other
smart-split requests returned invalid_request_error during the initial
check. Neither synthetic Trident check required a live failover.

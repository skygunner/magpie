# #4137 — fresh-device S3/R2 recovery scenario: verification and reply (2026-12-12)

## New activity
- xiaobaifly7 commented (comment 7631262702, 2026-12-11T18:53:34Z, English): fresh-device recovery over S3-compatible storage (Cloudflare R2, encrypted sync object ~68 MB) silently truncates at the 64 MiB cap (`internal/davsync/s3.go` L236 `io.ReadAll(io.LimitReader(res.Body, 64<<20))`), so config restore fails without warning; asks for the limit+1 / explicit-error approach and, ideally, write-side refusal before upload. Source-read only (v0.1.6044; same read in v0.1.6247 and main).

## Verification
- Upstream main at scan point `99be47a5f`: `internal/davsync/s3.go:236` is still `data, err = io.ReadAll(io.LimitReader(res.Body, 64<<20))` — claim confirmed.
- Our delivered `fix/4137-davsync-read-cap` (`3630d16b7` → `c778a03a1` → `3ff971ddd`):
  - all read paths (`dav.go`/`usage.go` dav+s3, `s3.go` get) use `readCapped` (`maxRead+1` byte detection, returns `errFileTooLarge` "the sync file is larger than the 64 MiB limit") — the reported fresh-device case surfaces as an explicit error instead of a truncated-JSON corruption path;
  - all write paths refuse `len(data) > maxRead` before sending (`errFileTooLarge`) — the reporter's "ideally" ask.
- No gap in the delivered fix; the comment independently validates its design.

## Reply
- Posted in Chinese (issue opener skygunner, Chinese): comment 7642041625, 2026-12-12T02:10:06Z, https://github.com/yetone/magpie/issues/4137#issuecomment-7642041625
- Author verified skygunner (ID 84759); body byte-identical to `reply-body.txt`; SHA-256 `ff67ae073d6a6d65fb665f458eac5f074e06cc58230522b4f1e765ee0402782f` (readback: `readback.json`).

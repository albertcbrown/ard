---
role: engineer
status: done
attempt: 1
---
The failed, retry and limited close-out comments now show the last whole blocks of the rendered transcript (about 30 lines) instead of cut-off raw JSON lines. The excerpt is scanned again and withheld if the scan flags or fails.

## Changes
- `internal/closeout/prepare.go`: `renderLog` is split so `buildBlocks` is reusable. `tailText` and `cleanTail` replace `lastLines`: whole blocks, a result stays with its tool call, and a single block over 30 lines is cut to its last 30 lines with a leading `…`. The 8 KiB cap is kept, dropping whole blocks first. The excerpt gets a second `Text` scan that fails closed.
- `internal/closeout/comment.go`: heading is now "Last log lines:". The link still points at the readable `.log`.
- Tests: new tail tests in `prepare_log_test.go` (claude, kimi, legacy JSONL only, unparsed line, whole blocks, long block, byte cap, scan fails closed). New goldens `failed_claude_tail` and `failed_kimi_tail`. Updated `failed_tail` and `usage_limit` goldens, `cause_test.go` and `reaper_test.go`.
- Docs: two sentences in `docs/proposal.md`, plus comments in `internal/closeout/doc.go` and `internal/redact/doc.go`.

## Testing
`go test ./internal/closeout ./internal/reaper ./internal/redact` passes. Goldens were regenerated with `-update` and checked by hand.

## Open issues
- `make lint` stops on `internal/roles/testdata/docs/skips/src/_x.go` (a parse error in a testdata file this change doesn't touch), so lint did not run to completion. `go vet ./internal/closeout` is clean.
- #1102, #1121 and #1110 may conflict on merge (`internal/closeout` and `docs/proposal.md`).

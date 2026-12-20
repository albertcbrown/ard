# Plan for #1294

## Implementation

### Steps
1. Edit `internal/ui/logfilter_test.go` (existing; same package `ui`, already imports `strings`, `testing`, `ansi`). Add `TestKeepStyledMatching`, table-driven, calling `keepStyledMatching(lines []string, seqs []uint64, re *regexp.Regexp) ([]string, []uint64)` from `internal/ui/logfilter.go:219`. Add `"regexp"` to the imports only if a case compiles a regexp directly; otherwise use the existing `compileFilter`. Reason: the helper has 0 of 5 statements covered. No production code changes.
2. Run `go test ./internal/ui/ -run 'KeepStyledMatching' -cover`, then `make lint test`.

### Network inputs
None.

### Test plan
File: `internal/ui/logfilter_test.go`, function `TestKeepStyledMatching`; command `go test ./internal/ui/` (then `make lint test`).
- Styled line matched on its visible text: lines `["\x1b[31merror\x1b[0m here", "ok"]`, seqs `[10,11]`, re `error`. Expect the first line returned unchanged (escapes kept) and seqs `[10]`.
- Match is on stripped text, not escapes: re `31m` or `\x1b` matches nothing. Expect empty results.
- No match: expect non-nil empty slices (`[]string{}`, `[]uint64{}`) and not nil.
- All match: every line and seq kept in order.
- Empty input: empty non-nil outputs.
- Seqs stay aligned with the kept lines when matches are non-adjacent (lines 0 and 2 kept, seqs `[a,c]`).

### Risk
Low. Test-only change in one file with no behaviour change, no protected paths, no public interfaces. #1285 touches ctllog.go, not this file.

### Size
S, under 50 changed lines. Files: `internal/ui/logfilter_test.go`.

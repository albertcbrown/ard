---
role: engineer
status: done
attempt: 1
---
Adds direct tests for `Locate` and `ValidRow` in the costblock package, so the missing-tests scanner finds a test that names each and runs its statements.

## Changes
- internal/costblock/costblock_test.go: table-driven `TestLocate` (no markers, End only, Begin only, End before Begin, LF/CRLF/single-newline separators, Begin at index 0, two regions, trailing text) and `TestValidRow` (stages, role length boundary at 31/32, bad characters).

## Testing
Ran `go test ./internal/costblock/`: pass. gofmt applied to the test file. No production code changed.

## Open issues
None.

# Plan for #820

## Implementation

### Steps
1. Edit `internal/merger/loop_test.go` (package `merger`, already imports `testing`, `time`, `config`): add `func TestLoopTickTimeout(t *testing.T)` next to the existing `Claims` test (around line 809). It uses `l := New(Deps{})` and asserts `l.TickTimeout(nil) == 5*time.Minute` and `l.TickTimeout(&config.Resolved{}) == 5*time.Minute`, mirroring `TestLoopTickTimeout` in `internal/reviewer/unit_test.go`. Reason: the scanner needs a test that calls `Loop.TickTimeout` by name. No production code changes.

### Network inputs
None.

### Test plan
- `TestLoopTickTimeout` (`internal/merger/loop_test.go`): nil config gives 5m; empty `&config.Resolved{}` gives 5m. Failure: any other value fails the test.
- Run: `go test ./internal/merger/ -run TestLoopTickTimeout`, then `go test -coverpkg=./... ./...` to confirm the statement is covered.

### Risk
Low: test-only change, no protected paths, interfaces or concurrency touched.

### Size
S: one file, `internal/merger/loop_test.go` (about 10 lines).

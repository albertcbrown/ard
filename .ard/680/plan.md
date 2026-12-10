# Plan for #680

## Implementation

### Steps
1. In `internal/reviewer/unit_test.go` (package `reviewer`, existing), add `TestLoopTickTimeout`. It builds `l := &Loop{}` (the method has a nil receiver-safe body, so no deps are needed) and asserts `l.TickTimeout(nil) == 5*time.Minute`. It also asserts `l.TickTimeout(&config.Resolved{})` returns the same value, since the config is ignored. Add imports `time` and `github.com/albertcbrown/ard/internal/config` to the file. This mirrors `internal/triage/loop_test.go:31`. No production code changes.

### Network inputs
None.

### Test plan
- `TestLoopTickTimeout` in `internal/reviewer/unit_test.go`: input is a nil config and an empty `config.Resolved`; expected result is 5 minutes in both cases.
- Command: `go test ./internal/reviewer -run TestLoopTickTimeout`, then `make lint test`.
- The scanner condition is that a test calls `Loop.TickTimeout` by name and executes it, which the test satisfies. Verify with `go test -coverpkg=./... ./internal/reviewer` and check that the line at `loop.go:154` is covered.
- Edge cases: nil config, which is the only one that matters.

### Risk
Low. Test-only change, no protected paths, no public interface change.

### Size
S. Files touched: `internal/reviewer/unit_test.go`.

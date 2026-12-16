# Plan for #1142

## Implementation

### Steps
1. In `internal/controller/scheduler_test.go`, `TestNextAtCountsDown`, line 421: change `first.Sub(time.Now())` to `time.Until(first)`. Reason: staticcheck S1024; same value.
2. Same function, line 426: change `first.Sub(time.Now())` to `time.Until(first)`. Both calls run inside `synctest.Test`, where `time.Until` uses the same fake clock as `time.Now`.
3. Run `make lint test` and confirm S1024 no longer reports for this file.

### Network inputs
None.

### Test plan
- Existing test `TestNextAtCountsDown` in `internal/controller/scheduler_test.go` must still pass: input is a 5-minute interval loop, and the expected result is that remaining time drops by exactly one second after `time.Sleep(time.Second)`.
- Command: `make lint test` (or `go test ./internal/controller -run TestNextAtCountsDown`).
- No new cases or failure cases: the change doesn't alter behaviour.

### Risk
Low. Test-only, with no public interface, migration, security or concurrency change. Not a protected path. Issue #1110 also edits this test file, so a merge conflict is possible, but these lines are unlikely to overlap.

### Size
S (about 2 changed lines). Files touched: `internal/controller/scheduler_test.go`.

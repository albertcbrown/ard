# Plan for #613

## Implementation

### Steps
1. In `internal/budget/notice_test.go` (`newNoticeEnv`, line 63), replace `t.Cleanup(func() { st.Close() })` with `t.Cleanup(func() { if err := st.Close(); err != nil { t.Errorf("close state store: %v", err) } })`. This satisfies errcheck and surfaces close failures. `t.Errorf` is allowed in Cleanup.

### Network inputs
None.

### Test plan
- Run `go test ./internal/budget/...` (all existing notice tests must pass unchanged).
- Run `make lint test`; errcheck must report nothing for `internal/budget`.
- Failure case: none new; a failing Close would now fail the test.

### Risk
Low. Test-only change, no protected paths, no public interfaces.

### Size
S (about 1 changed line). Files: `internal/budget/notice_test.go`.

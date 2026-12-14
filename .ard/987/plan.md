# Plan for #987

## Implementation

### Steps
1. In `internal/agentjob/job_test.go` (existing, package `agentjob`), add `TestInputDir`, a table-driven test calling `InputDir(n int) string` (defined in `internal/agentjob/job.go:20`). Cases are listed in the test plan. The test asserts equality and that the result is relative, has no `..`, and does not start with `.ard/` (so close-out never collects it). No production change. Add no new imports beyond `strings` and `path/filepath` (both are already imported or are in the stdlib).

### Network inputs
None.

### Test plan
- File: `internal/agentjob/job_test.go`, function `TestInputDir`.
- Cases (name, input, expected): `single digit` 7 -> `.ard-input/7`; `issue 987` 987 -> `.ard-input/987`; `zero` 0 -> `.ard-input/0`.
- Safety check: result is not absolute, `filepath.Clean` leaves it unchanged, and it does not have prefix `.ard/`.
- Command: `go test ./internal/agentjob/ -run TestInputDir`, then `make lint test`.
- Failure cases: none, since the function cannot fail.

### Risk
Low. Test-only change, no protected paths, no public interface change.

### Size
S. Files touched: `internal/agentjob/job_test.go`.

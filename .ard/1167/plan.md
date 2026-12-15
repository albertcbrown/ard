# Plan for #1167

## Implementation

### Steps
1. New file `internal/jobexec/reap_linux_test.go` (new), first line `//go:build linux`, package `jobexec`. No production code changes; `peekChild` in `internal/jobexec/reap_linux.go` stays as is.
2. Add `TestPeekChild` in it (no `t.Parallel`, since waitid(P_ALL) sees every child of the test process; the package's tests do not use `t.Parallel` today):
   - Case "no exited child": with no live children of the test process the call returns 0. Start a long-lived child (`exec.Command("sleep", "60")`), assert `peekChild() == 0` while it runs, with `t.Cleanup` that kills and `Wait`s it.
   - Case "exited child": start `exec.Command("true")` (or `sh -c 'exit 0'`) with `Start`. Poll `peekChild()` up to about 5 s (10 ms sleeps) until it equals `cmd.Process.Pid`. Assert that equality.
   - Case "not reaped": call `peekChild()` again and assert the same pid is still returned (WNOWAIT left the zombie). Then `cmd.Wait()` must succeed with no error, which proves the status was not taken, and a following `peekChild()` returns 0.
   Run the sub-cases sequentially inside one test so the child sets do not overlap. Take care that the "no exited child" check runs before any exited child exists.
3. Optionally cover `reapOrphans` early returns: when `os.Getpid() != 1` it returns immediately (call `reapOrphans(0)` and check an exited child is still peekable, then `Wait` it). Not required for the finding.

### Network inputs
None.

### Test plan
- `TestPeekChild/no_exited_child`: live `sleep` child, expect 0, file `internal/jobexec/reap_linux_test.go`.
- `TestPeekChild/exited_child`: `true` child, expect its pid.
- `TestPeekChild/not_reaped`: repeat peek returns same pid; `cmd.Wait()` returns nil; then peek returns 0.
- Command: `go test ./internal/jobexec/ -run TestPeekChild -count=1`, then `make lint test`. On macOS the file is excluded by the build tag; confirm with `GOOS=linux go vet ./internal/jobexec/`.
- Edge: flaky timing is avoided by polling with a deadline, not a fixed sleep. Failure case: on timeout, `t.Fatalf` with the last pid seen.

### Risk
Low. Test-only, no protected paths, no public interface. The only hazard is waitid seeing other tests' children; avoided by not running in parallel and by reaping its own child. Coverage counts only when the scan runs on Linux.

### Size
S. Files: `internal/jobexec/reap_linux_test.go` (new, about 60 lines).

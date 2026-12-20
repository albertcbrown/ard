# Plan for #1275

## Implementation

### Steps
1. `internal/reaper/sweep_test.go` (~line 104, the `t.Cleanup` closure): replace `workspace.RemoveAllWritable(p)` with `if err := workspace.RemoveAllWritable(p); err != nil { t.Errorf("cleanup %s: %v", p, err) }`. `RemoveAllWritable` (internal/executor/workspace/fs.go:50) returns `os.RemoveAll`'s error, which is nil for already-removed paths, so sweeps that delete the directories do not trip it. Reporting through the test follows the repo rule that errors are never swallowed.

### Network inputs
None.

### Test plan
- Run `go test ./internal/reaper/...`, then `make lint test`.
- Expected: the errcheck finding is gone and the existing sweep cases still pass.
- Edge case: directories the sweep already removed must not fail the cleanup (`os.RemoveAll` returns nil for missing paths).

### Risk
Low. Test-only change with no public interface, protected path or concurrency effect.

### Size
S, about 3 changed lines. Files: internal/reaper/sweep_test.go.

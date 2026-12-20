# Plan for #1276

## Implementation

### Steps
1. In `internal/reaper/sweep_test.go`, delete the unused field `now func() time.Time` (line 18) from the `sweepExec` struct. Both literals (lines 121 and 161) set only `fakeExec` and `dir`, and nothing reads `.now`, so no other edit is needed. The `time` import stays, because the file still uses `time.Hour` and `time.Duration`.
2. Run `make lint test` (or `go test ./internal/reaper/` and `make lint`) and confirm the `unused` finding is gone.

### Network inputs
None.

### Test plan
- No new tests. The existing `TestSweepOrphans` and the other tests in `internal/reaper/sweep_test.go` must still pass.
- Command: `go test ./internal/reaper/`, then `make lint test`.
- Failure case: if the build fails on an unused import, remove that import. This is not expected.

### Risk
Low. The change is test-only. It touches no protected path, public interface, migration, security-sensitive code or concurrency.

### Size
S: one line removed in `internal/reaper/sweep_test.go`.

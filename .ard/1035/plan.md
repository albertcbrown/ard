# Plan for #1035

## Implementation

### Steps
1. `internal/reaper/finishwith_test.go` lines 31, 65, 84: replace `defer st.Close()` with `defer func() { _ = st.Close() }()`. Reason: errcheck; a close failure at test teardown is not meaningful. (If a test has `t` in scope, `t.Cleanup(func() { if err := st.Close(); err != nil { t.Errorf("close store: %v", err) } })` is also fine; keep it consistent within the file.)
2. `internal/reaper/harness_test.go` line 82 (fake executor's cleanup method, which returns `error`): replace `os.RemoveAll(h.Worktree)` with `if err := os.RemoveAll(h.Worktree); err != nil { return err }`.
3. `internal/reaper/harness_test.go` line 153: change `t.Cleanup(func() { st.Close() })` to `t.Cleanup(func() { _ = st.Close() })`.
4. `internal/reaper/limit_test.go` line 29 (`fixtureResult`, read-only file): replace `defer f.Close()` with `defer func() { _ = f.Close() }()`.
5. `internal/reaper/usage_test.go` line 31: change to `t.Cleanup(func() { _ = st.Close() })`.
No production code changes. Issues 1033 and 1034 cover other packages; use the same idiom there for consistency.

### Network inputs
None.

### Test plan
- Run `go test ./internal/reaper/...`: all existing tests pass unchanged.
- Run `make lint test`: no errcheck findings under `internal/reaper`.
- Edge: the fake executor's cleanup now surfaces a RemoveAll error; tests use `t.TempDir` paths, so none is expected.

### Risk
Low. Test-only edits, no public interfaces, no protected paths, no migrations or concurrency changes.

### Size
S. Files: `internal/reaper/finishwith_test.go`, `harness_test.go`, `limit_test.go`, `usage_test.go`.

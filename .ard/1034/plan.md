# Plan for #1034

## Implementation

### Steps
1. `internal/prwatch/harness_test.go` line 124 (in `newHarness`): change `t.Cleanup(func() { st.Close() })` to `t.Cleanup(func() { _ = st.Close() })`. `state.Store.Close` returns an error (`internal/state/store.go:75`); the lint scanner flags the discarded result. This matches the existing pattern in `internal/costs/costs_test.go:50`.
2. `internal/prwatch/harness_test.go` line 132: change `t.Cleanup(func() { d.Close() })` to `t.Cleanup(func() { _ = d.Close() })`. `effects.DryRun.Close` returns an error (`internal/effects/dryrun.go:60`). Same pattern as `internal/costs/costs_test.go:366`.
3. `internal/prwatch/watch_test.go` line 137: change `t.Cleanup(func() { fresh.Close() })` to `t.Cleanup(func() { _ = fresh.Close() })`.
4. Run `make lint test`. Check that no errcheck findings remain in `internal/prwatch`.

### Network inputs
None.

### Test plan
- No new tests. The change touches test cleanup code only.
- Run `go test ./internal/prwatch/...`. Every existing test must still pass.
- Run `make lint test`. The three errcheck findings must be gone and no new findings may appear.
- Edge and failure cases: none. Cleanup behavior is unchanged, because the errors were already ignored.

### Risk
Low. The change is in test files only. It touches no protected paths, public interfaces, migrations, security-sensitive code or concurrency.

### Size
S. About 3 changed lines in `internal/prwatch/harness_test.go` and `internal/prwatch/watch_test.go`.

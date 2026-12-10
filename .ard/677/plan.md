# Plan for #677

## Implementation

### Steps
1. `internal/closeout/closer_test.go` line 430 (`TestDryRun`): replace `defer dr.Close()` with
   `defer func() { if err := dr.Close(); err != nil { t.Errorf("dr.Close: %v", err) } }()`. Reason: errcheck; errors are not swallowed (repo convention).
2. `internal/closeout/env_test.go` line 199 (newEnv): replace `t.Cleanup(func() { st.Close() })` with
   `t.Cleanup(func() { if err := st.Close(); err != nil { t.Errorf("st.Close: %v", err) } })`.
3. Run `make lint test`.

### Network inputs
None.

### Test plan
- No new cases; test-only change. Run `go test ./internal/closeout/` then `make lint test`.
- Failure case: if either Close returns an error in an existing test, it now surfaces as a test error. If that happens, check it is a real error and not a double close.

### Risk
Low. Test files only; no public interface, protected path, migration or concurrency change.

### Size
S (about 6 changed lines). Files: internal/closeout/closer_test.go, internal/closeout/env_test.go.

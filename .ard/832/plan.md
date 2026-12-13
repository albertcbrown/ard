# Plan for #832

## Implementation

### Steps
1. `internal/costs/costs_test.go:50` (in `newEnv`): replace `t.Cleanup(func() { st.Close() })` with `t.Cleanup(func() { if err := st.Close(); err != nil { t.Errorf("close store: %v", err) } })`. Reason: errcheck; report the error through the test.
2. `internal/costs/costs_test.go:366` (in `TestDryRunWritesOnlyTheLedger`): same change for `dr.Close()`, with message "close dry run".
3. `internal/costs/costs_test.go:405` (in `TestStoreErrorIsReturned`): this closes the store on purpose, and the cleanup from step 1 closes it a second time. Write `_ = e.st.Close()` (the error is irrelevant to the test). If step 1 then fails on the double close, make the step 1 cleanup ignore the error with `_ =` instead, and check what `state.Store.Close` returns on a second call.

### Network inputs
None.

### Test plan
- No new tests. Run `go test ./internal/costs/...`, then `make lint test`. Expected result: all three errcheck findings in `internal/costs` are gone and the tests pass.
- Failure case: if the double close in `TestStoreErrorIsReturned` reports an error, apply the fallback in step 3.

### Risk
Low. Test-only change, no protected paths, no public interface.

### Size
S. Files touched: `internal/costs/costs_test.go`.

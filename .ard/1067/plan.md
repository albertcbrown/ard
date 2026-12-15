# Plan for #1067

## Implementation

### Steps
1. `internal/triage/harness_test.go` line 221: change `t.Cleanup(func() { st.Close() })` to `t.Cleanup(func() { _ = st.Close() })`. Reason: errcheck; a cleanup callback cannot usefully return the error, and `_ =` is the pattern already used in `internal/costs/costs_test.go`.
2. Same file, line 229: change `t.Cleanup(func() { d.Close() })` to `t.Cleanup(func() { _ = d.Close() })`.
3. Run `make lint test`.

### Network inputs
None.

### Test plan
No new tests; behaviour is unchanged. Run `make lint test` (or `go test ./internal/triage/...`) and confirm that errcheck no longer reports the two findings in `internal/triage/harness_test.go`.

### Risk
Low. Test-only code, no protected paths, no public interfaces.

### Size
S. Files touched: `internal/triage/harness_test.go` (2 lines).

# Plan for #1062

## Implementation

### Steps
1. `internal/snapshot/eta_test.go` line 162 (in `TestSpendPeriodsAndLiveCost`): replace `t.Cleanup(func() { st.Close() })` with a cleanup that reports the error: `t.Cleanup(func() { if err := st.Close(); err != nil { t.Errorf("close store: %v", err) } })`. Reason: errcheck, and a failed close should fail the test.
2. `internal/snapshot/mirror_helper_test.go` line 73 (in `toEdges`, which has no `*testing.T`): replace `fmt.Sscanf(name, "%d", &e.Number)` with `_, _ = fmt.Sscanf(name, "%d", &e.Number)`. Reason: a non-numeric test blocker name deliberately leaves Number at 0, so the error is explicitly discarded. Add a one-line comment saying so. `fmt` stays imported.

### Network inputs
None.

### Test plan
- Existing `TestSpendPeriodsAndLiveCost` (`internal/snapshot/eta_test.go`) must still pass; no new cases, as this changes test helpers only.
- Run `go test ./internal/snapshot/...`, then `make lint test`. Expect no errcheck findings in `internal/snapshot`.
- Failure case: none reachable; Close on a healthy temp-dir store returns nil.

### Risk
Low. Test-only files, no protected paths, public interfaces, migrations or concurrency.

### Size
S (about 5 changed lines). Files: `internal/snapshot/eta_test.go`, `internal/snapshot/mirror_helper_test.go`.

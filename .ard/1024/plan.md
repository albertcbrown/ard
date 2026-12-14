# Plan for #1024

## Implementation

### Steps
1. `internal/limits/notify/notify_test.go` line 77, in `newEnv`: replace `t.Cleanup(func() { st.Close() })` with a closure that checks the error: `t.Cleanup(func() { if err := st.Close(); err != nil { t.Errorf("close state: %v", err) } })`. Reason: errcheck reports the dropped error.
2. Same file, line 268, in `TestDryRunWritesLedger`: replace `defer dr.Close()` with `defer func() { if err := dr.Close(); err != nil { t.Errorf("close dry run: %v", err) } }()`. Reason: same finding. If `dr.Close` does not return an error, the linter output would not have flagged it, so no signature change is needed.
3. Run `make lint test`. Do not add `//nolint` or change `.golangci` config.

### Network inputs
None.

### Test plan
- Existing tests in `internal/limits/notify/notify_test.go` (`go test ./internal/limits/notify/...`, then `make lint test`) must pass.
- Expected: golangci-lint reports no errcheck findings in this package.
- Edge/failure: a Close error now fails the test through `t.Errorf`. No new test is needed.

### Risk
Low. Test-only change, no protected paths, no public interfaces.

### Size
S. Files touched: `internal/limits/notify/notify_test.go`.

# Plan for #1033

## Implementation

### Steps
1. `internal/merger/harness_test.go` line 90 (`newHarness`, `st` from `state.Open`): replace `t.Cleanup(func() { st.Close() })` with
   `t.Cleanup(func() {
   	if err := st.Close(); err != nil {
   		t.Errorf("close store: %v", err)
   	}
   })`. `(*state.Store).Close` returns error (internal/state/store.go:75).
2. Same file, line 97 (`d` from `effects.NewDryRun`): same pattern for `d.Close()` (`(*effects.DryRun).Close` returns error), message "close dry-run".
3. Same file, line 226 in `(*harness).tick`: `h.logs.Write([]byte(out))` becomes
   `if _, err := h.logs.Write([]byte(out)); err != nil { h.t.Fatalf("write logs: %v", err) }`. The named return `err` is already declared in `tick`, so use a different name (`werr`) to avoid shadowing it. `syncBuf.Write` wraps bytes.Buffer, which never fails, so this is purely for the linter.

### Network inputs
None.

### Test plan
- No new tests; this is a test-helper-only change. Run `go test ./internal/merger/...`, then `make lint test`.
- Expected: the three errcheck findings in `internal/merger/harness_test.go` disappear and all existing merger tests still pass.
- Failure case: if Close fails, the test now reports it via `t.Errorf`.

### Risk
Low. Test-only file, no public interface, no protected paths, no migrations, no security-sensitive code. The helper is shared by many merger tests, so run the whole package.

### Size
S. Files touched: `internal/merger/harness_test.go`.

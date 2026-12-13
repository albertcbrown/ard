# Plan for #833

## Implementation

### Steps
1. `internal/deps/deps_test.go` line 149, in `newEnv`: replace `t.Cleanup(func() { st.Close() })` with
   `t.Cleanup(func() {
   	if err := st.Close(); err != nil {
   		t.Errorf("close state store: %v", err)
   	}
   })`
   Reason: errcheck flags the ignored error; reporting it through the test follows the repo rule that errors are never swallowed. `t.Errorf` is allowed in cleanup functions.

### Network inputs
None.

### Test plan
- Existing tests in `internal/deps` exercise `newEnv`; they must still pass: `go test ./internal/deps/`.
- Lint: `make lint` reports no errcheck finding for `internal/deps/deps_test.go`.
- Full check before commit: `make lint test`.
- Failure case: none needed; a close error would fail the calling test.

### Risk
Low. Test-only change, no protected paths, no public interfaces.

### Size
S (about 5 changed lines). Files: `internal/deps/deps_test.go`.

# Plan for #789

## Implementation

### Steps
1. `internal/agent/kimi/display_test.go`, in `displayFile` (line 18): replace `defer f.Close()` with `t.Cleanup(func() { _ = f.Close() })`. Reason: satisfies errcheck; closing a read-only test file cannot meaningfully fail.
2. `internal/agent/kimi/parse_test.go`, in `parseFile` (line 20): same replacement. `Parse` runs before the function returns, so the file is still open when it reads; Cleanup only closes it after the test, which is later than before and harmless. If a plain `defer func() { _ = f.Close() }()` is preferred, it is equivalent here.
3. Run `make lint test`.

### Network inputs
None.

### Test plan
- Existing tests in `internal/agent/kimi` (TestParseSuccess and the display tests) must still pass unchanged. Command: `go test ./internal/agent/kimi/` then `make lint test`.
- Edge: a missing testdata file still fails via `t.Fatal` before the cleanup is registered.
- No new tests; the change is lint-only.

### Risk
Low. Test-only change, no public interfaces, no protected paths, no concurrency.

### Size
S. Files: internal/agent/kimi/display_test.go, internal/agent/kimi/parse_test.go.

# Plan for #788

## Implementation

### Steps
1. In `internal/agent/claude/display_test.go`, helper `displayFile` (line 18): replace `defer f.Close()` with
   `defer func() { _ = f.Close() }()`. Reason: errcheck flags the unchecked error; a read-only file's close error is irrelevant, so it is discarded explicitly. Alternative: `t.Cleanup(func() { if err := f.Close(); err != nil { t.Error(err) } })` if the project's lint config prefers checked closes.
2. Run `make lint test`; confirm no errcheck finding remains for this file.

### Network inputs
None.

### Test plan
- Existing `TestDisplaySynthetic` and other tests in `internal/agent/claude/display_test.go` must still pass unchanged.
- Command: `make lint test` (or `go test ./internal/agent/claude/`).
- Edge/failure cases: none new; test-only change.

### Risk
Low. Test-only, one line, no protected paths, public interfaces or concurrency touched.

### Size
S. Files touched: `internal/agent/claude/display_test.go`.

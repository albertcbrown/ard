# Plan for #546

## Implementation

### Steps
1. `internal/scanner/loop.go` (lines 53-55): replace the three one-line methods' bare declarations by adding a doc comment directly above each, starting with the method name, and keep the bodies as they are:
   - `// Name returns "scanners", the loop's name in logs and the controller.` above `func (l *Loop) Name() string`.
   - `// Claims reports that the loop claims work: it always returns true.` above `Claims` (not reported by the scanner, but it is the neighbour with the same gap; documenting it is cheap).
   - `// Interval returns PollInterval; the resolved config is not consulted.` above `Interval`.
   gofmt keeps one-line bodies fine with comments between them; add a blank line between the methods only if gofmt wants it.
2. `internal/scanner/store.go` (line 103): add `// Error describes why the scan failed: a timeout, decode errors, or the wrapped error, in that order of precedence.` above `func (e *ScanError) Error() string`. Check the rest of the switch before finalising the wording.
3. Run `make lint test` (or `go test ./internal/scanner/` and `go vet ./internal/scanner/`).

### Network inputs
None.

### Test plan
- No new tests: the change is comment-only. Run `make lint test`; the existing tests in `internal/scanner` must still pass.
- Edge case: gofmt/`make fmt` leaves no diff.

### Risk
Low. Comments only; no protected paths, interfaces or behaviour change.

### Size
S. Files: `internal/scanner/loop.go`, `internal/scanner/store.go`.

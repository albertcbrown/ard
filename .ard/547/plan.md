# Plan for #547

## Implementation

### Steps
1. `internal/scanner/store.go:115`: add a doc comment directly above `func (e *ScanError) Unwrap() error`, starting with its name, e.g. `// Unwrap returns the underlying error so errors.Is and errors.As can see it.` Comment only; no behaviour change. This clears the docs finding.

### Network inputs
None.

### Test plan
- No new tests (comment-only change). Run `make lint test`; expect pass.
- Edge: `gofmt` must leave the file unchanged (`make fmt`).

### Risk
Low. Comment only; no protected paths, interfaces, migrations or concurrency touched.

### Size
S. Files: `internal/scanner/store.go` (1 line).

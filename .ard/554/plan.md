# Plan for #554

## Implementation

### Steps
1. `internal/worker/guard.go` line 61: add a doc comment directly above `func (r Reject) String() string`, starting with the name: `// String renders the rejection as "path:line: why", "path: why" or just the reason, with the path clipped to maxPathRune runes. It never includes file content.` No code change.

### Network inputs
None.

### Test plan
No new tests (comment only). Run `make lint test`; both must pass. Edge case: confirm the comment begins with `String` so the docs scanner clears the finding.

### Risk
Low. Comment only; no protected paths, interfaces or behaviour touched.

### Size
S. File touched: `internal/worker/guard.go`.

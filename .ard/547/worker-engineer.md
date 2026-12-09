---
role: engineer
status: done
attempt: 1
---
Adds the missing doc comment above the exported `ScanError.Unwrap` method, clearing the docs scanner finding. Comment only; no behaviour change.

## Changes
- internal/scanner/store.go: one-line doc comment starting with the method name.

## Testing
Ran gofmt on the package (no diffs) and `go build ./internal/scanner` (passes). No tests added, since the change is comment-only. Did not run the full `make lint test`.

## Open issues
None.

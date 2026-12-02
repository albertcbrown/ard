---
role: engineer
status: done
attempt: 1
---
Adds doc comments to the three exported HTTP methods the docs scanner flagged, each starting with the method name.

## Changes
- internal/github/http.go: doc comments for PinIssue, RemoveLabel (idempotent on 404) and MergePR (SHA guard, 405 to ErrNotMergeable, 409 to ErrConflict).

## Testing
gofmt reports no issues and `go build ./internal/github` succeeds. Comments only, so no tests were added; I did not run `make lint test`.

## Open issues
None.

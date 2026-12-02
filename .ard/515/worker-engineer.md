---
role: engineer
status: done
attempt: 1
---
Adds doc comments to three exported `HTTP` methods that the docs scanner flagged as undocumented. Comment-only change.

## Changes
- `internal/github/http.go`: doc comments for `HTTP.Identity`, `HTTP.GetPermission` and `HTTP.GetVariable`, each starting with the method name.

## Testing
Ran `gofmt -l` on the package (clean) and `go test ./internal/github` (pass). Did not run the full `make fmt lint test` or re-run the docs scanner. No new tests, since no behaviour changed.

## Open issues
None.

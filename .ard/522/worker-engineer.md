---
role: engineer
status: done
attempt: 1
---
Adds Go doc comments to the three exported HTTP client methods the docs scanner reported as undocumented. No behaviour changes.

## Changes
- internal/github/http.go: doc comments on HTTP.UpdateIssue, HTTP.UpdateLabel and HTTP.UpdatePR, each starting with the method name.

## Testing
Ran gofmt (clean) and `go build ./internal/github` (passes). Did not run `make lint test`; the change is comments only.

## Open issues
None.

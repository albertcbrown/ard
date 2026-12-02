---
role: engineer
status: done
attempt: 1
---
Adds Go doc comments to the three undocumented exported HTTP client methods, as the docs scanner reported. No behaviour change.

## Changes
- internal/github/http.go: doc comments on HTTP.CreateIssue, HTTP.CreateLabel and HTTP.CreatePR, each starting with the method name.

## Testing
Ran `go test ./internal/github` (pass) and `gofmt -l` (clean). Did not run the full `make lint test`. No new tests, since only comments changed.

## Open issues
None.

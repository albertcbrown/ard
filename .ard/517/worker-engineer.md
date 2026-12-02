---
role: engineer
status: done
attempt: 1
---
Adds Go doc comments to the three exported HTTP client methods the docs scanner reported as undocumented. Comments only; no behaviour change.

## Changes
- internal/github/http.go: doc comments for ListIssues, ListLabels and ListPRFiles, each starting with the method name.

## Testing
Ran `gofmt -l internal/github` (clean), `go vet ./internal/github` (clean) and `go test ./internal/github` (pass). `make lint test` timed out in this environment while downloading modules, so the full target was not completed.

## Open issues
- The full `make lint test` did not finish here; the docs scanner was not re-run.

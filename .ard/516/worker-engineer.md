---
role: engineer
status: done
attempt: 1
---
Adds doc comments to three exported GitHub client methods that the docs scanner reported as undocumented. Comments only; no behaviour change.

## Changes
- internal/github/http.go: doc comments on HTTP.ListComments, HTTP.ListCheckRuns and HTTP.ListCommitStatuses, each starting with the method name.

## Testing
gofmt reports nothing; `go build` and `go test ./internal/github` pass. `make lint test` was not run in full.

## Open issues
None.

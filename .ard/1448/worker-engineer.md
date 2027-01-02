---
role: engineer
status: done
attempt: 1
---
Adds a doc comment to the exported `TestsError.Error` method so the docs scanner no longer reports it. Comment only, no behaviour change.

## Changes
- internal/triage/tests.go: two-line doc comment starting with `Error`, above `TestsError.Error`.

## Testing
`make lint test` timed out after 2 minutes here, so I did not see it finish. Instead I ran `gofmt -l internal/triage` (clean), `go vet ./internal/triage` and `go test ./internal/triage`. All three pass.

## Open issues
- The full `make lint test` did not complete in this environment.

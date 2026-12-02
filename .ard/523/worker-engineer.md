---
role: engineer
status: done
attempt: 1
---
Adds the three missing doc comments reported by the docs scanner in internal/github. No behaviour change.

## Changes
- internal/github/errors.go: doc comments on RateLimitError.Error and HTTPError.Error.
- internal/github/types.go: doc comment on the ReasonCompleted const block.

## Testing
Ran go vet and go test for ./internal/github (pass) and gofmt -l (clean). No new tests, since only comments changed.

## Open issues
- The full `make lint test` timed out at the 2-minute tool limit here, so it was not run to completion; only the package-scoped checks above were run.

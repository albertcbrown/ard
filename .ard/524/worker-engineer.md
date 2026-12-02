---
role: engineer
status: done
attempt: 1
---
Adds the missing doc comments the docs scanner reported in internal/github. Comments only; no behaviour change.

## Changes
- internal/github/errors.go: doc comments on RepoMovedError.Error and RepoMovedError.Unwrap.
- internal/github/types.go: block comment on the StateOpen/StateClosed/StateAll const block.

## Testing
Ran gofmt (clean), go build ./... and go test ./internal/github; all pass. Did not run make lint or the full suite.

## Open issues
None.

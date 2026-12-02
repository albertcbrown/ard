---
role: engineer
status: done
attempt: 1
---
Adds a doc comment above the exported State const block in the executor package, clearing the docs scanner finding. No behaviour change.

## Changes
- internal/executor/executor.go: comment above the const block starting Prepared.

## Testing
gofmt -l internal/executor reports nothing and go build ./internal/executor succeeds. Comment-only change, so no tests were added and the full make lint test was not run.

## Open issues
None.

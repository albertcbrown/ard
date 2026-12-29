---
role: engineer
status: done
attempt: 1
---
Adds the missing doc comment on `DockerUnavailableError.Error`, as the docs scanner reported. Comment only; no behaviour change.

## Changes
- internal/executor/errors.go: doc comment above `Error`.

## Testing
gofmt reports no diff and `go build ./internal/executor` passes. Did not run the full `make lint test`, since only a comment changed.

## Open issues
None.

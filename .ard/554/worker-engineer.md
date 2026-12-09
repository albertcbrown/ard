---
role: engineer
status: done
attempt: 1
---
Adds the missing doc comment on `Reject.String` so the docs scanner finding clears. Comment only; no behaviour change.

## Changes
- internal/worker/guard.go: doc comment above `Reject.String`, starting with its name.

## Testing
gofmt clean and `go build ./internal/worker` passes. No tests added (comment only); I did not run `make lint test`.

## Open issues
None.

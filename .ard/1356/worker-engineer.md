---
role: engineer
status: done
attempt: 1
---
Bumps the direct dependency github.com/charmbracelet/x/ansi from v0.12.2 to v0.12.3 (patch release).

## Changes
- go.mod: ansi requirement set to v0.12.3.
- go.sum: hashes updated by the go tool (checksum database); no other modules changed.

## Testing
Ran `go get`, `go mod tidy`, `go build ./...`, `go mod verify` and `make lint test`; all pass.

## Open issues
None.

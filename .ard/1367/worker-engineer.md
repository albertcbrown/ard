---
role: engineer
status: done
attempt: 1
---
Bumps the direct dependency github.com/charmbracelet/x/ansi from v0.12.3 to v0.12.4 (patch release), as the plan describes.

## Changes
- go.mod: ansi requirement set to v0.12.4.
- go.sum: v0.12.3 hashes replaced by v0.12.4 hashes (written by the go tool).

## Testing
Ran `go get`, `go mod tidy`, `go build ./...` and `go mod verify` (all modules verified); no other requirement changed. `go test ./internal/ui/...` passes. No source changes were needed.

## Open issues
- The full `go test ./...` run exceeded the tool's two-minute limit here (cold module cache, heavy sqlite build), so only the ui package, the module's user, was tested. `make lint` was not run.

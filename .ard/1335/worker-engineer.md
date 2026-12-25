---
role: engineer
status: done
attempt: 1
---
Bumps the direct dependency charmbracelet/x/ansi from v0.12.1 to v0.12.2 (patch release).

## Changes
- go.mod, go.sum: ansi v0.12.2 via `go get` and `go mod tidy`. Tidy also moved three indirect requirements that v0.12.2 pulls in: bitset v1.30.1, go-colorful v1.5.0 and go-runewidth v0.0.34.

## Testing
Ran `go build ./...`, `go mod verify` and `make lint test`. All pass, including internal/ui.

## Open issues
- Open issue #1295 (bubbletea bump) also edits go.mod and go.sum, so a rebase may be needed.

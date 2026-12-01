---
role: engineer
status: done
attempt: 1
---
Adds a doc comment above the exported const block in the costblock package, starting with `Begin`, so the docs scanner no longer reports it. No code changes.

## Changes
- internal/costblock/costblock.go: two-line doc comment above the `Begin`/`End`/`MaxBlockBytes`/`MaxBodyRunes` const block.

## Testing
Ran `go test ./internal/costblock` (pass), `gofmt -l` (clean) and `go doc ./internal/costblock Begin` (shows the new comment). Did not run the full `make lint test`; the change is comment-only.

## Open issues
None.

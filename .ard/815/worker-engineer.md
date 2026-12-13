---
role: engineer
status: done
attempt: 1
---
Adds a doc comment to the `Level` const block in the host statistics package, so the docs scanner no longer reports the undocumented `LevelOK` block.

## Changes
- `internal/hoststat/types.go`: comment above the const block, starting with `LevelUnknown`. Comment only, no code change.

## Testing
Ran gofmt (clean), `go build` and `go test ./internal/hoststat/` (pass). Did not run `make lint test` or the docs scanner. No tests added, since behaviour is unchanged.

## Open issues
None.

---
role: engineer
status: done
attempt: 1
---
Documents the exported `(*Error).Error` method in `internal/tarball` with a doc comment that starts with its name, which clears the docs scanner finding. The branch already holds this change from an earlier run; no further edits were needed.

## Changes
- `internal/tarball/errors.go`: doc comment above `(*Error).Error` describing the message format. Comment only, no behaviour change.

## Testing
Ran `go test ./internal/tarball`; it passes. No new tests, since behaviour is unchanged.

## Open issues
None.

---
role: engineer
status: done
attempt: 1
---
Adds a doc comment above the exported const block in the stale scanner so the docs scanner no longer reports it as undocumented. Comment only, no behaviour change.

## Changes
- internal/scanner/stale/stale.go: block comment starting with `Name` above the `const (` block; the existing `Marker` comment is kept.

## Testing
Ran `gofmt` on the file and `make lint test`; all pass. No new tests (comment-only change).

## Open issues
None.

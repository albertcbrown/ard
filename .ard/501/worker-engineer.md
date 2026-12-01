---
role: engineer
status: done
attempt: 1
---
Adds the three missing doc comments on exported methods of `Live` in internal/effects, so the docs scanner no longer reports them. Comments only; no behaviour change.

## Changes
- internal/effects/live.go: doc comments for `Live.PinIssue`, `Live.RemoveLabel` and `Live.Push`, each starting with the method name.

## Testing
Ran gofmt (clean) and `go build ./internal/effects` (ok). Did not run the full `make lint test`; comments only.

## Open issues
None.

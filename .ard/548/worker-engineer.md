---
role: engineer
status: done
attempt: 1
---
Adds doc comments to the three exported `Closer` methods so the docs scanner no longer reports them. Comments only; no behaviour change.

## Changes
- internal/scanner/stale/stale.go: doc comments on `Closer.Name`, `Closer.Interval` and `Closer.Tick`; gofmt realigned the two one-line methods.

## Testing
Ran `gofmt` on the file (clean) and `go test ./internal/scanner/stale` (pass). Did not run the full `make lint test`.

## Open issues
None.

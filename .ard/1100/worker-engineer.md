---
role: engineer
status: done
attempt: 1
---
Removes the `//nolint:errcheck` directive in the scanner database transaction helper by explicitly discarding the deferred rollback error, which is the safety-net rollback after commit.

## Changes
- internal/state/scannerdb/findings.go: `defer tx.Rollback() //nolint:errcheck` becomes `defer func() { _ = tx.Rollback() }()`.

## Testing
Ran gofmt (clean) and `go test ./internal/state/scannerdb/...` (pass). `grep nolint` in the package finds nothing. No new tests; behaviour is unchanged. I did not run `make lint test`.

## Open issues
None.

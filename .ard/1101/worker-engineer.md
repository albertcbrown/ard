---
role: engineer
status: done
attempt: 1
---
Replaces a `//nolint:errcheck` directive on the deferred transaction rollback in the migration code with an explicit discard, so the lint finding is resolved without hiding it.

## Changes
- internal/state/sqlitex/migrate.go: `defer tx.Rollback() //nolint:errcheck` is now `defer func() { _ = tx.Rollback() }()`. Behaviour is unchanged.

## Testing
Ran gofmt, `go vet` and `go test` on ./internal/state/sqlitex/...; all pass. No nolint remains in the package. No new tests, as behaviour is unchanged.

## Open issues
None.

---
role: engineer
status: done
attempt: 1
---
Replaces the `//nolint:errcheck` directives on deferred transaction rollbacks with an explicit discard of the rollback error, so the lint scanner's findings are resolved without hiding anything. Behaviour is unchanged.

## Changes
- internal/state/jobs.go: five `defer tx.Rollback() //nolint:errcheck` lines now read `defer func() { _ = tx.Rollback() }()`.
- internal/state/usage.go: the same replacement in the record-step-usage path.

## Testing
Ran gofmt -l, go vet ./internal/state/... and go test ./internal/state/...; all pass. No new tests, since the change is behaviour-preserving.

## Open issues
- Two other nolint directives of the same kind remain in internal/state/scannerdb/findings.go and internal/state/sqlitex/migrate.go. They are outside this issue's listed findings, so I left them.

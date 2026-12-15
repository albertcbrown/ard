# Plan for #1101

## Implementation

### Steps
1. `internal/state/sqlitex/migrate.go` line 126, in `apply`: replace `defer tx.Rollback() //nolint:errcheck` with `defer func() { _ = tx.Rollback() }()`. The rollback is a safety net; after `Commit` it returns `sql.ErrTxDone`, and on failure (or the early `return nil` when another process already applied the version) the real error is already returned, so discarding it is correct. Same idiom as the plans for #1100 and #1075. Touch only this package.
2. Run `gofmt -l internal/state/sqlitex`, `go vet ./internal/state/sqlitex/...`, `go test ./internal/state/sqlitex/...`, then `grep -rn nolint internal/state/sqlitex` to confirm none remains.

### Network inputs
None.

### Test plan
- No new tests; behaviour is unchanged. Existing tests in `internal/state/sqlitex` (`migrate_test.go`, `open_test.go`) must pass, then `make lint test`.
- Edge case: successful migration still commits (rollback after commit is a no-op).
- Failure case: if the scanner still reports the finding, grep for remaining `nolint` in the package.

### Risk
Low. One line, no public interface, migration logic, security or concurrency change, no protected paths.

### Size
S (1 changed line). Files: internal/state/sqlitex/migrate.go.

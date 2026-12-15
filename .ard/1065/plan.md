# Plan for #1065

## Implementation

### Steps
1. `internal/state/sqlitex/open.go` (`Open`, lines ~47, 61, 66, 73, 77): on each error path, replace bare `db.Close()` with `_ = db.Close()`. The original error is the one worth returning; a Close failure on a handle that failed setup adds nothing. Add one comment above the first occurrence saying so. No behaviour change.
2. `internal/state/sqlitex/migrate.go` (`Migrate`, lines 89, 98, 101): replace `rows.Close()` with `_ = rows.Close()` on the two error paths. For the final `rows.Close()` after the loop (line 101), check it: `if err := rows.Close(); err != nil { return 0, fmt.Errorf("close schema_version rows: %w", err) }`.
3. `internal/state/sqlitex/migrate_test.go` (line 21 `t.Cleanup(func() { db.Close() })`, line 135 `defer db.Close()` in a goroutine): use `if err := db.Close(); err != nil { t.Errorf("close db: %v", err) }` in the cleanup; in the goroutine use `defer func() { _ = db.Close() }()` (do not call t methods in a way that races; `t.Errorf` is also safe from goroutines, so either works).
4. `internal/state/sqlitex/open_test.go` (line 24 `defer db.Close()`): `defer func() { _ = db.Close() }()` or a `t.Errorf` check.
5. Run `make lint test`. Confirm no remaining errcheck findings in `internal/state/sqlitex`. Do not add `//nolint` comments.

### Network inputs
None.

### Test plan
- Existing tests in `internal/state/sqlitex` (`migrate_test.go`, `open_test.go`) cover Open and Migrate success and failure paths; they must still pass unchanged. Command: `go test ./internal/state/sqlitex/...` then `make lint test`.
- Edge: Migrate with a corrupt schema_version row (the scan-error path) still returns the "scan schema_version" error, not a Close error.
- Edge: Migrate on a schema newer than the binary still returns `ErrSchemaTooNew`.
- Failure: Open on an unreachable path still returns the original ping or pragma error.

### Risk
Low. Behaviour is unchanged except one new error return when closing the rows after a successful read. No protected paths, public interfaces, migrations, or concurrency changes.

### Size
S. Files: `internal/state/sqlitex/open.go`, `migrate.go`, `migrate_test.go`, `open_test.go`.

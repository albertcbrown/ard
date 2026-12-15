# Plan for #1100

## Implementation

### Steps
1. `internal/state/scannerdb/findings.go` line 229, in `(*DB).tx`: replace `defer tx.Rollback() //nolint:errcheck` with `defer func() { _ = tx.Rollback() }()`. The rollback is a safety net; after `Commit` it returns `sql.ErrTxDone`, and on failure the original error is returned, so discarding the error is correct. This is the same idiom as the plans for #1075 and #1101. Keep the change inside this package so the pull requests do not overlap.
2. Run `gofmt -l internal/state/scannerdb`, `go vet ./internal/state/scannerdb/...`, `go test ./internal/state/scannerdb/...`, then `grep -rn nolint internal/state/scannerdb` to confirm no directive remains.

### Network inputs
None.

### Test plan
- No new tests; the change keeps behaviour identical. Existing tests in `internal/state/scannerdb` must pass (`go test ./internal/state/scannerdb/...`), then `make lint test`.
- Edge case: commit paths still succeed (rollback after commit is a no-op).
- Failure case: if the scanner still reports the finding, grep for remaining `nolint` in the package.

### Risk
Low. One line in one package, with no public interface, migration, security or concurrency change, and no protected paths.

### Size
S (1 changed line). Files: internal/state/scannerdb/findings.go.

# Plan for #823

## Implementation

### Steps
1. In `internal/state/scannerdb/db_test.go`, add `TestName` (new) after `TestPath`. It opens a DB with the existing `newDB(t)` helper, which uses scanner name "cve", and asserts `d.Name() == "cve"`. This gives the missing call to `DB.Name` (db.go:77). No production code changes.

### Network inputs
None.

### Test plan
- `TestName` in `internal/state/scannerdb/db_test.go`: input is a DB from `newDB`, expected `Name()` is `"cve"`.
- Optional second case: open with `Open(ctx, t.TempDir(), "stale-2", Options{})` and expect `"stale-2"`, so the test does not depend on the helper's name.
- Run `go test ./internal/state/scannerdb/ -run TestName`, then `make test`.
- Coverage check: `go test -coverpkg=./... ./...` should report `DB.Name` as covered (`go tool cover -func`).
- Failure case: none, the accessor cannot fail.

### Risk
Low. This is test-only. It touches no protected paths, public interfaces, migrations or concurrency.

### Size
S. Files touched: `internal/state/scannerdb/db_test.go`. The change is about 10 lines.

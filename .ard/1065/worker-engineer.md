---
role: engineer
status: done
attempt: 1
---
Resolves the errcheck findings in the sqlitex package by handling or explicitly discarding every unchecked Close return.

## Changes
- open.go: `_ = db.Close()` on error paths, with a comment that the original error is the one returned.
- migrate.go: `_ = rows.Close()` on the two error paths; the final rows.Close after the loop is now checked and returns a wrapped error.
- migrate_test.go, open_test.go: cleanup checks db.Close via t.Errorf; deferred closes in the goroutine and open test discard the error.

## Testing
`go test ./internal/state/sqlitex/` passes and gofmt is clean. I did not run `make lint`, so the absence of errcheck findings is unconfirmed.

## Open issues
None.

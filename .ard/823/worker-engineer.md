---
role: engineer
status: done
attempt: 1
---
Adds a test that calls `DB.Name`, which no test ran before, so the scanner's missing-tests finding is resolved.

## Changes
- `internal/state/scannerdb/db_test.go`: new `TestName`. It checks the name from the `newDB` helper ("cve") and a DB opened as "stale-2".

## Testing
Ran `go test ./internal/state/scannerdb/`, which passes, and `gofmt -l`, which reports nothing. I did not run `make test` or the coverage command.

## Open issues
None.

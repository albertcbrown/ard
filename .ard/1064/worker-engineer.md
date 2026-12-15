---
role: engineer
status: done
attempt: 1
---
Resolves the errcheck findings in the scannerdb package by checking or explicitly discarding each `Close` return value. Behaviour is unchanged.

## Changes
- db.go: `Open` error paths discard the `db.Close()` error explicitly, since the original error is returned.
- findings.go, runs.go: `defer rows.Close()` becomes a deferred closure that discards the error (`rows.Err()` is already checked).
- db_test.go: the cleanup for `d` now reports a close error via `t.Errorf`; the other `Close` calls discard the error explicitly.

## Testing
`go test ./internal/state/scannerdb/` passes. `golangci-lint run ./internal/state/scannerdb/...` reports 0 issues. gofmt is clean. No new tests were added. I did not run the full `make lint test`.

## Open issues
- The plan suggested `t.Errorf` for more of the `*DB` handles in tests. I applied it only to the shared cleanup, and the remaining test closes are discarded explicitly.

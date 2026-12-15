---
role: engineer
status: done
attempt: 1
---
Makes the unchecked Close/Chmod calls in internal/state explicit so errcheck passes, with no behaviour change.

## Changes
- internal/state/*.go: `defer rows.Close()` becomes `defer func() { _ = rows.Close() }()`; `db.Close()` in the Open failure paths becomes `_ = db.Close()`.
- internal/state/*_test.go: test closes and the cleanup `os.Chmod` discard errors explicitly; the reaper test's close before reopening now fails the test on error.

## Testing
`gofmt -l internal/state` is clean. `go test ./internal/state/` passes. `golangci-lint run ./internal/state/` reports 0 issues. No new tests, since behaviour is unchanged.

## Open issues
None.

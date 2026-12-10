---
role: engineer
status: done
attempt: 1
---
Adds a test that calls Closer.Tick by name through a controller environment, so the missing-tests scanner sees it run.

## Changes
- internal/scanner/stale/stale_test.go: new TestTick with two subtests: closing an eligible issue (closed not-planned), and a token-auth identity returning ErrNoBotIdentity with no writes.

## Testing
Ran `go test ./internal/scanner/stale/ -run TestTick -cover` and the full package tests; all pass. gofmt is clean. I did not run `make lint test`.

## Open issues
None.

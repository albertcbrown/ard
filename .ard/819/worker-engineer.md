---
role: engineer
status: done
attempt: 1
---
Adds test coverage for `Live.AddBlockedBy`, which no test ran, by extending the existing Live forwarding tests. No production code changes.

## Changes
- `internal/effects/effects_test.go`: an `AddBlockedBy` row in `TestLiveForwarding` (writer call and wrapped `ErrNotFound`), and both arguments added to the "synthetic numbers rejected" checks.

## Testing
Ran `go test -coverpkg=./... ./internal/effects -run TestLive`; it passes. gofmt reports nothing. I did not run `make lint test`.

## Open issues
- The optional logging test from the plan was not added.

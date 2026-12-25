---
role: engineer
status: done
attempt: 1
---
Adds a test that calls `Fake.PeekBlockedBy` by name, fixing the missing-tests finding. No production code changed.

## Changes
- `internal/github/fake/fake_test.go`: new `TestPeekBlockedBy` covering live blocker state and reason after closing, no call counting (versus `BlockedBy`), unknown issue, foreign-repo ref passthrough, and returned-slice copy.

## Testing
Ran `go test ./internal/github/fake/ -run TestPeekBlockedBy -race` and the full fake package tests; both pass. gofmt reports nothing. `make lint test` was not run.

## Open issues
None.

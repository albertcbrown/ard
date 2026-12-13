---
role: engineer
status: done
attempt: 1
---
Adds unit tests that call Store.RecentJobs and ValidModel by name, so the missing-tests findings are covered. No production code changed.

## Changes
- internal/state/recentjobs_test.go (new): TestRecentJobs covers the empty store, newest-first order, exclusion of scanner jobs, the limit, and a cancelled context returning an error.
- internal/state/validmodel_test.go (new): table-driven TestValidModel with valid and invalid ids (length bounds, space, newline, semicolon, non-ASCII).

## Testing
Ran `go test` in internal/state: passes. gofmt reports nothing. I did not run `make lint test`.

## Open issues
- The plan's same-instant ordering case (id descending) is not tested, because ULID order within one clock instant is not guaranteed to be deterministic.

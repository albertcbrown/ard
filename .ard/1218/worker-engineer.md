---
role: engineer
status: done
attempt: 1
---
Removes the unused test helper `asRole` from the reaper test harness, clearing the `unused` lint finding.

## Changes
- internal/reaper/harness_test.go: deleted `asRole`. gofmt needed no realignment.

## Testing
Ran `go vet ./internal/reaper/` and `go test ./internal/reaper/`; both pass. Did not run `make lint`.

## Open issues
None.

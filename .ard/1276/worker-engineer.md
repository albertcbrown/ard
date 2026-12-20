---
role: engineer
status: done
attempt: 1
---
Removes the unused `now` field from the `sweepExec` test helper, clearing the `unused` lint finding.

## Changes
- internal/reaper/sweep_test.go: deleted the unused `now func() time.Time` field.

## Testing
Ran `go test ./internal/reaper/`: passes. gofmt reports nothing. I did not run `make lint`.

## Open issues
None.

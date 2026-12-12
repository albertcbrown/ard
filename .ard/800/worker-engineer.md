---
role: engineer
status: done
attempt: 1
---
Adds a table-driven test for the job page source's committed-log method, which the missing-tests scanner reported as never run. Test-only; no production change.

## Changes
- internal/servecmd/jobinfo_test.go: `TestJobInfoCommittedLog` with cases for a committed log, no log, a log outside the time window, and an unknown job; plus a compile-time check that `jobInfoSource` satisfies `committedLogs`.

## Testing
Ran `go test ./internal/servecmd -run TestJobInfo -cover`: passes. gofmt reports no issues. I did not run the full `make lint test`.

## Open issues
None.

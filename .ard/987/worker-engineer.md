---
role: engineer
status: done
attempt: 1
---
Adds a table-driven unit test that calls InputDir by name, so the missing-tests finding is resolved. No production change.

## Changes
- internal/agentjob/job_test.go: new TestInputDir with cases for 7, 987 and 0, plus a check that the path is relative, clean and not under .ard/.

## Testing
Ran `go test ./internal/agentjob/`; passes. gofmt reports no issues. Did not run `make lint test`.

## Open issues
None.

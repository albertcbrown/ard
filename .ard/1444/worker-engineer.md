---
role: engineer
status: done
attempt: 1
---
Adds a table-driven unit test that calls PlanSectionLines by name, which resolves the missing-tests finding. No production code changes.

## Changes
- internal/closeout/allow_test.go: new TestPlanSectionLines with eight cases (first section, later section, duplicates, no match, empty plan, fenced heading, CRLF, no trailing newline). It also checks that the line count matches the PlanSection count.

## Testing
- `go test ./internal/closeout` passes; gofmt reports no issues.
- `make lint test` was not run.

## Open issues
None.

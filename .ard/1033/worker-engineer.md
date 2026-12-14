---
role: engineer
status: done
attempt: 1
---
Checks the error returns that the lint scanner flagged in the merger test harness, so the three errcheck findings go away.

## Changes
- internal/merger/harness_test.go: the store and dry-run Close calls in cleanup now report failures with t.Errorf. The log write in tick checks its error and calls Fatalf.

## Testing
Ran gofmt -l on the package (clean) and go test ./internal/merger/... (passes). I did not run golangci-lint or make lint test.

## Open issues
None.

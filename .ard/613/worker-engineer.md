---
role: engineer
status: done
attempt: 1
---
The test cleanup in the budget notice tests now checks the error from closing the state store, fixing the errcheck finding.

## Changes
- internal/budget/notice_test.go: the cleanup reports a failed Close with t.Errorf.

## Testing
Ran `go test ./internal/budget/...`: pass. gofmt reports nothing. golangci-lint and `make lint` were not run.

## Open issues
None.

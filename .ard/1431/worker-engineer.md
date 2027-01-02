---
role: engineer
status: done
attempt: 1
---
Adds tests for the three untested functions in internal/operator: NeedsHumanAdded, opError.Error and opError.Unwrap. No production code changes.

## Changes
- internal/operator/writer_test.go (new): TestOpErrorWrapsCause, TestAppendFailureIsOpError (Append on a closed writer returns an *opError wrapping os.ErrClosed) and a table test TestNeedsHumanAdded.

## Testing
Ran `go test -coverpkg=./... ./internal/operator/`: passes. gofmt reports nothing. I did not run `make lint test`.

## Open issues
None.

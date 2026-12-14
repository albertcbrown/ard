---
role: engineer
status: done
attempt: 1
---
Fixes the nine unchecked-error lint findings in internal/gitx. Cleanup-path Close calls are discarded explicitly, ChangedSince now reports a snapshot Close error, and test setup calls fail the test on error.

## Changes
- snapshot.go: error-path `s.Close()` calls become `_ = s.Close()`; `checkLimits` closes the read-only root via a deferred `_ =` closure.
- local.go: `ChangedSince` uses named results and returns a wrapped Close error when it otherwise succeeded; the export root close and the failure-path `f.Close()` calls in `writeExported` are explicitly discarded.
- checkout_test.go: `os.MkdirAll` and `os.WriteFile` errors call `t.Fatal`.
- inspect_test.go: deferred `s.Close()` discarded explicitly; `f.Close()` and the `s.Close()` before the object-count check call `t.Fatal` on error; the helper's close is discarded.

## Testing
`go test ./internal/gitx/` passes. `golangci-lint run ./internal/gitx/...` reports 0 issues. gofmt reports nothing. I did not run the full `make lint test`.

## Open issues
- No test was added for a Close failure in ChangedSince, as the plan says to skip it unless a simple seam exists.

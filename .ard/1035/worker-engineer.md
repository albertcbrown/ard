---
role: engineer
status: done
attempt: 1
---
Handles the unchecked Close and RemoveAll return values in the reaper package's tests, so errcheck no longer reports them.

## Changes
- internal/reaper/finishwith_test.go, limit_test.go: `defer func() { _ = x.Close() }()`.
- internal/reaper/harness_test.go, usage_test.go: `t.Cleanup(func() { _ = st.Close() })`; the fake executor's cleanup now returns the `os.RemoveAll` error.

## Testing
Ran `go test ./internal/reaper/`: passes. gofmt reports nothing. golangci-lint was not run.

## Open issues
None.

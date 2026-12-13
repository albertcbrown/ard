---
role: engineer
status: done
attempt: 1
---
Reports the error from `st.Close` in the `newEnv` test helper's cleanup instead of ignoring it, which clears the errcheck finding.

## Changes
- internal/deps/deps_test.go: the cleanup in `newEnv` calls `t.Errorf` when `st.Close()` returns an error.

## Testing
Ran `go test ./internal/deps/`, which passes, and `gofmt -l`, which reports nothing. I did not run `make lint`.

## Open issues
None.

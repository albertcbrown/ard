---
role: engineer
status: done
attempt: 1
---
Assigns the Close errors in three prwatch test cleanups to the blank identifier, so errcheck no longer reports them. Cleanup behavior is unchanged.

## Changes
- internal/prwatch/harness_test.go: `_ = st.Close()` and `_ = d.Close()` in cleanups.
- internal/prwatch/watch_test.go: `_ = fresh.Close()` in a cleanup.

## Testing
Ran `go test ./...` in internal/prwatch; it passes. I did not run `make lint`.

## Open issues
- The linter was not run here, so the errcheck result is unconfirmed.

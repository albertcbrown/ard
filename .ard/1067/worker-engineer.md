---
role: engineer
status: done
attempt: 1
---
Discards the Close errors explicitly in two t.Cleanup callbacks so errcheck no longer reports them. Behaviour is unchanged.

## Changes
- internal/triage/harness_test.go: `st.Close()` and `d.Close()` in cleanup callbacks became `_ = st.Close()` and `_ = d.Close()`.

## Testing
Ran `go test ./internal/triage/`; it passes. I did not run golangci-lint or `make lint`.

## Open issues
None.

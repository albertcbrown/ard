---
role: engineer
status: done
attempt: 1
---
Silences the three errcheck findings in the costs tests by explicitly discarding the `Close` errors.

## Changes
- internal/costs/costs_test.go: `_ = st.Close()` and `_ = dr.Close()` in cleanups, `_ = e.st.Close()` in TestStoreErrorIsReturned.

## Testing
`go test ./internal/costs/...` passes; `golangci-lint run ./internal/costs/...` reports 0 issues.

## Open issues
- The plan suggested reporting close errors via `t.Errorf`. I used `_ =` instead, the plan's own fallback, because the store is closed twice in TestStoreErrorIsReturned and a second close could report a spurious error. I did not run the `t.Errorf` variant.

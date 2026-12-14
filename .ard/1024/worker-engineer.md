---
role: engineer
status: done
attempt: 1
---
Checks the error returns of the two unchecked Close calls in the notify package's test file and reports failures with t.Errorf, clearing the errcheck findings.

## Changes
- internal/limits/notify/notify_test.go: the `st.Close` cleanup in `newEnv` and the deferred `dr.Close` in `TestDryRunWritesLedger` now check the error.

## Testing
- `go test ./internal/limits/notify/`: pass.
- `golangci-lint run ./internal/limits/notify/...`: 0 issues.
- gofmt reports nothing. No new tests were needed.

## Open issues
None.

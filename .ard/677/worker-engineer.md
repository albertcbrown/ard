---
role: engineer
status: done
attempt: 1
---
Checks the errors returned by Close in two closeout tests, which clears the two errcheck findings. A failing Close now fails the test.

## Changes
- internal/closeout/closer_test.go: TestDryRun's deferred dr.Close reports a non-nil error with t.Errorf.
- internal/closeout/env_test.go: newEnv's cleanup does the same for st.Close.

## Testing
Ran `go test ./internal/closeout`, which passes. Ran golangci-lint on the package: no errcheck findings remain. I did not run `make lint test` as a whole.

## Open issues
- golangci-lint still reports 6 staticcheck findings in the package (for example QF1001 in rolefile.go:460). They are unrelated to this change and I left them alone.

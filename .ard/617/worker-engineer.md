---
role: engineer
status: done
attempt: 1
---
Adds tests for the fake GitHub client's PR-file methods, which no test exercised.

## Changes
- internal/github/fake/fake_test.go: new tests for ListPRFiles and SetPRFiles covering the empty default, set then list, copy isolation, not-found errors (unknown number, plain issue), a one-shot injected failure, and the panic on an unknown number.

## Testing
Ran `go test ./internal/github/fake/`; all pass, and gofmt reports nothing. I did not run `make lint test` or the coverage check.

## Open issues
None.

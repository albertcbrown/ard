---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The one-line change replaces `WriteString(fmt.Sprintf(...))` with `fmt.Fprintf(&b, ...)` in the closeout cause test. It is behaviour-neutral and matches the issue and plan. Approved.

## Checks
- Lint: `golangci-lint run ./internal/closeout/...` no longer reports QF1012. It still reports ST1018 findings in review_test.go, which this change does not touch. Issue 1145 covers them.
- Tests: `go test ./internal/closeout -run TestCauseFailedWithTail` passes.
- Diff coverage: the changed line is in a test that runs and passes.

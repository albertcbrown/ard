---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change wraps both unchecked `Close` calls in error-checking closures exactly as plan.md describes. It touches only the test file. Approved.

## Checks
- Lint: `golangci-lint run ./internal/limits/notify/...` reported 0 issues.
- Tests: `go test ./internal/limits/notify/` passed.
- Diff coverage: skipped. The change only alters cleanup code in tests, and both closures run whenever their tests run.

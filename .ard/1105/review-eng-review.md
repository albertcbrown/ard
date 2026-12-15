---
role: eng-review
status: done
attempt: 1
verdict: approve
---
All three rewrites are exact De Morgan equivalents of the original conditions and match plan.md. Short-circuit order is kept, so `hd[i-1]` is only read when `i > 0`. Approved.

## Checks
- Lint: `golangci-lint run ./internal/redact/...` reported 0 issues. I did not run `make lint`.
- Tests: `go test ./internal/redact/...` passed.
- Diff coverage: skipped. The change only rewrites existing boolean conditions and adds no new lines of logic.

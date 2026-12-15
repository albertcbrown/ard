---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change wraps each unchecked Close, Release and Fprintln call from the issue's 19 findings in `_ =` or a deferred closure. It does not change behaviour and matches the issue. Approved.

## Checks
- Lint: `golangci-lint run ./internal/servecmd/...` reports no errcheck findings in the six changed files. The 27 errcheck findings that remain are in other files, such as rebuild.go and budget_test.go, which this issue does not list. Three staticcheck findings in serve.go and serve_test.go are on lines the change did not touch.
- `go vet ./internal/servecmd/` was run; it printed only dependency download messages.
- Diff coverage: skipped; the change adds no logic, only discarded error returns.

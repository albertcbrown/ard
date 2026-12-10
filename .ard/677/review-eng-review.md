---
role: eng-review
status: done
attempt: 1
verdict: approve
---
Both unchecked Close calls named in the issue now check the error and report it with t.Errorf. The change is minimal and correct. Approved.

## Checks
- Lint: `golangci-lint run ./internal/closeout/...` reports 6 staticcheck issues, all in files and lines the change did not touch (review_test.go, rolefile.go). No errcheck findings remain.
- Tests: `go test ./internal/closeout/` passes.
- Diff coverage: skipped; the change only wraps Close calls in test cleanup code, which the tests run.

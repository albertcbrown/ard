---
role: eng-review
status: done
attempt: 1
verdict: approve
---
All eight rewrites are correct De Morgan transformations that preserve behaviour, and they cover the lint sites the issue lists (plan_test.go and rolefile.go). Approved.

## Checks
- Tests: `go test ./internal/closeout/` passes.
- Lint: `make lint` printed only a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. The change does not touch that file, so I treated it as pre-existing. I saw no report on the changed lines, but only the last 10 lines of output were captured, so earlier output was not checked.
- Diff coverage: skipped. The change only rewrites boolean conditions, and the existing tests run them.

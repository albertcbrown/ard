---
role: eng-review
status: done
attempt: 1
verdict: approve
---
All six De Morgan rewrites are logically equivalent to the originals, and each touches only the flagged line. Approved.

## Checks
- Lint: `make lint` printed only dependency downloads and one parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a file the change does not touch. It did not show a result for the changed files, so I checked each rewrite by hand instead.
- Tests: `go test ./internal/ui` passes.
- Diff coverage: skipped. The change only rewrites conditions, and the ui tests that exercise them pass.

---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds two doc comments above ExitError.Error and ExitError.Unwrap, exactly as plan.md describes. It changes no code, and the comments are accurate. Approved.

## Checks
- Lint: `make lint` was not run. `gofmt -l internal/cli/app.go` reports nothing.
- Build: `go build ./internal/cli/` succeeds.
- Diff coverage: skipped; the change adds only comments.

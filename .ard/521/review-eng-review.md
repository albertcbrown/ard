---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change only adds doc comments to `HTTP.SearchIssues`, `HTTP.RequiredChecks` and `HTTP.UpdateBranch`, as issue #521 asks. Each comment matches the code. Approved.

## Checks
- Lint: `make lint` was not run, because the change adds only comments. `gofmt -l internal/github` reports nothing.
- Diff coverage: skipped; the change adds no executable lines.
- Comment accuracy: the `repo:` prefix, the default of 100 and cap of 1000, the first-page-only fallback, the sorted unevaluated rule types, the 202 success and the 422 wrapping `ErrConflict` all match the code.

## Previous findings
- The previous review had no findings, so there is nothing to check.

---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change only adds doc comments to `HTTP.SearchIssues`, `HTTP.RequiredChecks` and `HTTP.UpdateBranch`, as issue #521 asks. I checked each comment against the code and they are accurate. Approved.

## Checks
- Lint: `make lint` was not run, because the change adds only comments. `gofmt -l internal/github` reports nothing.
- Diff coverage: skipped; the change adds no executable lines.
- Comment accuracy:
  - `SearchIssues`: the `repo:` prefix, the default of 100, the cap of 1000 and the use of `h.fail` match the code.
  - `RequiredChecks`: the first-page-only fallback to an empty result, the three unevaluated rule types and their sort order match the code.
  - `UpdateBranch`: a 202 counts as success and a 422 wraps `ErrConflict`, as the comment says.

## Previous findings
- The previous review had no findings, so there is nothing to check.

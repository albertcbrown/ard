---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change only adds doc comments to `HTTP.SearchIssues`, `HTTP.RequiredChecks` and `HTTP.UpdateBranch`, which is what issue #521 asks for. Each comment starts with the method name, and I checked each against the code. Approved.

## Checks
- Lint: no `make lint` was run, because the change adds only comments. `gofmt -l internal/github` reports nothing.
- Diff coverage: skipped; the change adds no executable lines.
- Comment accuracy:
  - `SearchIssues`: the default of 100, the cap of 1000, the `repo:` prefix and the use of `h.fail` all match.
  - `RequiredChecks`: the first-page-only fallback, `Unevaluated` and its sort order match.
  - `UpdateBranch`: a 202 counts as success and a 422 wraps `ErrConflict`, as the comment says.

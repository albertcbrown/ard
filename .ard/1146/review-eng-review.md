---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change replaces two invisible literal characters (U+200B, U+202E) in one test string with \u200b and \u202e escapes. The string value is unchanged, so this fixes the ST1018 finding without changing behaviour. Approved.

## Checks
- Tests: `go test ./internal/committer/` passes.
- Lint: `staticcheck` could not run here. The installed binary was built with an older Go and failed on export data version errors. I checked the change by hand instead: the original line had the literal characters and the new one uses escapes.
- Diff coverage: skipped. The change adds no new logic, and the existing test line is still executed.

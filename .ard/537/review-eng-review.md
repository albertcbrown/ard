---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds only a doc comment to Fake.UpdatePR, which is what the issue asks for. The comment matches the code: it updates the title and body from the non-nil fields, bumps UpdatedAt, and wraps ErrNotFound for a missing or non-PR number. Approved.

## Checks
- Lint: `gofmt -l internal/github/fake` reports nothing. I did not run the repository's own lint entry point.
- Diff coverage: skipped; the change adds only comment lines.

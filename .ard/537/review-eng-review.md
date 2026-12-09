---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds only a doc comment to Fake.UpdatePR. It starts with the method name, as the issue asks, and it matches the code. The method sets title and body from the non-nil fields, bumps UpdatedAt, and wraps ErrNotFound for a missing or non-PR number. Approved.

## Checks
- Lint: `gofmt -l internal/github/fake` reports nothing. I did not run `make lint`, because the change adds only comment lines.
- Diff coverage: skipped; the change adds no code lines.

## Previous findings
- The previous review had no findings; nothing to re-check.

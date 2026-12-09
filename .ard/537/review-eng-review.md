---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds only a doc comment to Fake.UpdatePR, and it matches the code: it updates title and body from non-nil fields, bumps UpdatedAt, and wraps ErrNotFound for a missing or non-PR number. Approved.

## Checks
- Lint: `gofmt -l internal/github/fake` reports nothing. I did not run `make lint`.
- Diff coverage: skipped; the change adds only comment lines.

## Previous findings
- The previous review had no findings; nothing to re-check.

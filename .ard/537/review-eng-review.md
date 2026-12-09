---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds only a doc comment to Fake.UpdatePR. It starts with the method name and matches the code: title and body are set from the non-nil fields, UpdatedAt is bumped, and ErrNotFound is wrapped for a missing or non-PR number. Approved.

## Checks
- Lint: `gofmt -l internal/github/fake` reports nothing. I did not run `make lint`, because the change adds only comment lines.
- Diff coverage: skipped; the change adds no code lines.

## Previous findings
- The previous review had no findings; nothing to re-check.

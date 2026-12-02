---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds doc comments to ListPRs, ListReviewComments and ListReviews in internal/github/http.go. I checked each comment against the code and they match: the state default, the owner-prefixed head filter and the pagination. Approved.

## Checks
- Lint: not run; the change only adds comment lines, so it cannot affect compilation or formatting.
- Diff coverage: skipped; the change adds no code lines.

## Previous findings
- The previous review (approve) had no findings, so there is nothing to resolve.

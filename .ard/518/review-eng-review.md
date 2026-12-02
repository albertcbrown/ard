---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds doc comments to the three methods the issue lists (ListPRs, ListReviewComments, ListReviews). Each starts with the method name, sits directly above its declaration, and matches the code (state defaults to open, head is owner-prefixed, all pages are returned). Approved.

## Checks
- Lint: `make lint` not run; the change only adds comment lines. `gofmt -l internal/github` reports nothing.
- Diff coverage: skipped; the change adds no code lines.

## Previous findings
- The previous review (approve) had no findings, so there is nothing to resolve.

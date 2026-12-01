---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds doc comments to the three exported methods the issue lists (ListPRs, ListReviewComments, ListReviews). The comments match the code: the state default, the owner-prefixed head filter and the pagination all behave as described. Approved.

## Checks
- Lint: not run; the change only adds comment lines and cannot affect compilation or formatting.
- Diff coverage: skipped; the change adds no code lines.

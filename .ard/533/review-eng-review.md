---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds doc comments to the three exported methods the issue lists (ListReviewComments, ListReviews, ListRulesets). Each comment starts with the method name and matches the code. Approved.

## Checks
- Lint: no repository lint entry point was run. `gofmt -l internal/github/fake` reported nothing. `go vet` was started but only downloaded dependencies in this sandbox, so I treat it as not completed.
- Diff coverage: skipped; the change adds only comments.

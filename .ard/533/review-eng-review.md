---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change only adds doc comments to ListReviewComments, ListReviews and ListRulesets in the fake, and they match the method bodies. Approved.

## Checks
- Lint: no repository lint entry point was run. `gofmt -l internal/github/fake` reported nothing.
- Diff coverage: skipped; the change adds only comments.

## Previous findings
- The previous round had no findings. Its approval still holds.

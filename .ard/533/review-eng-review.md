---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds doc comments to ListReviewComments, ListReviews and ListRulesets, and each matches its method body. It touches only comments. Approved.

## Checks
- Lint: `gofmt -l internal/github/fake` reported nothing. I did not run `make lint`. `go vet` only downloaded dependencies and printed no findings.
- Diff coverage: skipped; the change adds only comments.

## Previous findings
- The previous round had no findings. Its approval still holds.

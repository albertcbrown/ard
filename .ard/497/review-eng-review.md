---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds the three doc comments the issue lists, each starting with the method name. They match the code's behaviour. Approved.

## Checks
- Lint: `gofmt -l internal/effects` reports nothing. I did not run `make lint`.
- Diff coverage: skipped; the change adds only comments, no code lines.

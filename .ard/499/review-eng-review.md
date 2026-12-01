---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds three doc comments, each starting with the method name, for the three findings in the issue. It changes no code and the comments match the behaviour. Approved.

## Checks
- Lint: the repository lint entry point was not run. `gofmt -l internal/effects` reported nothing.
- Diff coverage: skipped; the change adds only comments.

## Previous findings
- The previous review had no findings, so there is nothing to carry over.

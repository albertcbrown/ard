---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds three doc comments and no code. Each comment matches the behaviour of the function it documents. Approved.

## Checks
- Lint: `gofmt -l internal/effects` reports nothing. I did not run `make lint`.
- Diff coverage: skipped; the change adds only comments, no code lines.

## Previous findings
- The previous review had no findings.

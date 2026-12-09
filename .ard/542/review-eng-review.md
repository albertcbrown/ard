---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change only adds doc comments for the three findings in the issue: the const block, `Janitor.Name` and `Janitor.Interval`. It changes no behaviour. Approved.

## Checks
- `go build ./internal/janitor/` succeeds, and `gofmt -l internal/janitor` prints nothing.
- I did not run `make lint`, only the build and format check above.
- Diff coverage: skipped; the change adds only comments and no code lines.

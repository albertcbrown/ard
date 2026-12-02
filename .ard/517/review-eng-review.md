---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds doc comments to the three exported methods the issue lists (ListIssues, ListLabels, ListPRFiles) and changes no code. Each comment starts with the method name, and the ListIssues description matches its implementation. Approved.

## Checks
- `gofmt -l internal/github` printed nothing, and `go build ./internal/github` produced no errors. I did not run `make lint`.
- Diff coverage: skipped, because the change adds comment lines only.

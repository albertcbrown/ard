---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds doc comments to UpdateIssue, UpdateIssueBody and UpdateBranch, each starting with the method name, and they match the code's behaviour. There are no code changes. Approved.

## Checks
- Lint: `gofmt -l internal/effects` prints nothing. I did not run `make lint`, because the change only adds comments.
- Diff coverage: skipped; the change adds no code lines.

## Previous findings
The previous review had no findings.

---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds three doc comments, each starting with the method name, exactly as plan.md describes. No code changes, and the comments match the code's behaviour (the `bad` check returning ErrSyntheticTarget, and UpdateIssueBody delegating to UpdateIssue).

## Checks
- Lint: `gofmt -l internal/effects` prints nothing. I did not run `make lint`; the change is comments only. `go vet` was started but only fetched dependencies in its output, so I have no result from it.
- Diff coverage: skipped; the change adds no code lines.

---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds three doc comments, each starting with the method name, and no code. They match the code, so this is approved.

## Checks
- Lint: no repository lint entry point was run; the change is comment-only. `gofmt -l internal/github/fake` reports nothing.
- Build: `go build ./internal/github/fake` produced no errors (only dependency download lines).
- Diff coverage: skipped; the change adds no code lines.
- ListComments was re-read against its code: it skips comments before `since` when non-zero and fails for an unknown issue or injected fault. The ListCheckRuns and ListCommitStatuses comments match the copy-and-fault behaviour.

## Previous findings
- The previous review had no findings.

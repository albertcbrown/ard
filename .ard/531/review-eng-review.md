---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds three doc comments, each starting with the method name, and no code changes. The claims match the code, so this is approved.

## Checks
- Lint: `make lint` not run; the change is comment-only. `gofmt -l internal/github/fake` reported nothing. `go vet` could not finish here because dependencies had to be downloaded.
- Diff coverage: skipped; the change adds no code lines.
- Claims checked against the code: ListComments skips comments before `since` when it is non-zero and fails for an unknown issue or an injected fault (`beginRead` calls `popFail`). ListCheckRuns and ListCommitStatuses return copies and fail on an injected fault. All three are accurate.

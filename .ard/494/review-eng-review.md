---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds three doc comments to DryRun.DryRun, MarkReady and DeleteBranch, each starting with the method name as the issue asks. It changes no code. Approved.

## Checks
- Lint: no repository lint target was run. I ran `gofmt -l internal/effects`, which reported nothing, and `go build ./internal/effects`, which succeeded.
- Diff coverage: skipped; the change adds only comments.

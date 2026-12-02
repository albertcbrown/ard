---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change moves the exported UntrustedHeader out of the unexported size-limit const block and adds a doc comment that starts with its name. This is what the issue and plan ask for, and the value is unchanged. Approved.

## Checks
- Lint: no repository lint entry point was run. `gofmt -l internal/agentjob` reports nothing, and `go build ./internal/agentjob/` succeeds.
- Diff coverage: skipped. The change adds only a comment and a declaration split, with no new logic.

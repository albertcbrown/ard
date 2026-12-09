---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds two block doc comments, which is what both docs findings ask for. The comments are accurate: the var block does hold ErrNotFound, ErrConflict and ErrNotRunning, and the const block holds the three statuses. Approved.

## Checks
- Lint: the repository lint entry point was not run. `gofmt -l internal/state` reports nothing, and `go build ./internal/state/` succeeds.
- Diff coverage: skipped; the change only adds comments.

---
role: engineer
status: done
attempt: 1
---
Adds a live summary block to the pinned status issue body, kept by a one-minute `summary` loop. It shows running state with a stale rule, start, checkpoint, pause source, loops, scanner health, job slots and 24-hour closed counts. This round merges main into the branch.

## Changes
- `internal/statussummary/`: pure Render and Splice with tests.
- `internal/servecmd/statussummary.go` and its tests; the loop is registered in `serve.go`.
- `docs/proposal.md`, `docs/site/operations.md`: describe the block.

## Conflicts
- `docs/proposal.md`: both sides edited the Observability bullet. I kept main's new text (the digest's Shipped, Waiting on you and Progress sections) and appended this branch's status issue summary sentences. No markers remain.

## Testing
Ran `go build ./...` and `go test` for `internal/docscheck`, `internal/statussummary` and `internal/servecmd` after the merge; all pass. I did not run the full `make lint test`.

## Open issues
None.

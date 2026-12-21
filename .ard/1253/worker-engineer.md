---
role: engineer
status: done
attempt: 1
---
Keeps a live summary block in the pinned status issue body, written by a one-minute `summary` loop. It shows the running state with a stale rule, start, checkpoint, pause source, loops, scanner health, job slots and 24-hour closed counts. It leaves out the host name.

## Changes
- `internal/statussummary/`: pure Render and Splice, with tests.
- `internal/servecmd/statussummary.go` and its tests: the loop, registered in `serve.go`.
- `docs/proposal.md`, `docs/site/operations.md`: describe the block. The Observability bullet is now the base bullet plus one added "Status issue summary" passage.

## Testing
Ran `go test ./internal/docscheck`, which passes. The Go code was not changed this round. The earlier round's `go test ./internal/statussummary ./internal/servecmd` passed. I did not run the full `make lint test`.

## Review findings
- `docs/proposal.md` line 615: fixed. The bullet had duplicated base text. I restored the base bullet and inserted only the summary passage. `git diff` against the base shows one changed line, with 1,607 added characters and nothing removed. "Starter drift (#1264)" now occurs once.
- `internal/servecmd/statussummary.go` line 237: not changed. The finding is low severity and not blocking. Last tick and Checkpoint change every minute, so closed counts alone rarely need a write.

## Open issues
None.

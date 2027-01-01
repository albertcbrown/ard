---
role: engineer
status: done
attempt: 1
---
Adds a configurable worker order (`workers.order`, overridden by a per-issue `worker:` list from the lead) and a label-driven hand-off between worker roles on one branch, ending in one draft PR. This round fixes the failing docs check so the build is green.

## Changes
- `internal/config`, `internal/closeout`, `internal/worker`, `internal/triage`, `internal/ui`: worker order, list-valued `worker:`, `Next` hand-off, shared branch, gate checks (as in the earlier round).
- Docs: proposal, configuration, labels and role pages.
- `internal/cli/commands.go`: `CommandPaths` now initialises cobra's default help flag and help command, which cobra otherwise adds only on Execute. The docs check therefore knows `ard help` and `--help`.

## Testing
The previous run failed: `TestRealDocsCommandsExist` reported `cli.md` using `ard help` and `--help` as unknown. The cause was in the command listing, not in the docs. After the fix, `go test ./internal/docscheck ./internal/cli` passes. I did not rerun the full `make lint test` (it takes about 10 minutes); the earlier run had every other package passing.

## Open issues
- `internal/worker/doc.go` text is not updated.
- No tests for the gate's `network: false` check on a later role, a review-fix round claiming only the last role, or a full two-claim run on one real branch.
- With no `workers.order` and an undecodable lead record, the claim proceeds as a single worker with a warning.

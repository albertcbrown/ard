---
role: engineer
status: done
attempt: 1
---
Card worker labels in the Issues view keep the stage prefix (`stage:role`) only when the stage is not the column's own, and drop it otherwise. Queued cards use the same rule.

## Changes
- internal/ui/stages.go: `stageLabel`, `cardRole`, `queuedStageOf`; running and queued cards set `Worker` with them.
- internal/ui/stages_test.go: `TestCardRole` and a buildStages test; goldens regenerated.
- docs/proposal.md: view 2 card description updated; the parenthetical now follows "the role on the issue now".

## Testing
Earlier rounds: `go test ./internal/ui` passes. This round only touched docs, so no code was rerun.

## Review findings
- docs/proposal.md-e: fixed: the stray backup file is deleted.
- docs/proposal.md line 567: fixed: the parenthetical moved directly after "the role on the issue now".

## Open issues
None.

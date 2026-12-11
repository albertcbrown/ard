---
role: engineer
status: done
attempt: 1
---
Turns the dashboard's Next tick box into one aligned line per loop (name, live countdown, `every`), replacing the countdown bar; this round resolves a merge conflict with main in the design doc.

## Changes
- internal/ui (model, stages, view, dashboard): per-loop rows with a countdown computed at each redraw; narrow boxes drop `every` first, then shorten names with `…`; scanner rows share the columns.
- internal/ui tests and goldens: updated for the new layout.
- docs/proposal.md: dashboard bullet describes the new Next tick rows.

## Conflicts
- docs/proposal.md: kept this branch's rewritten view 1 (dashboard) bullet and main's new view 2 (Issues) bullet; markers removed.

## Testing
Ran `go build ./...` and `go test ./internal/ui` after the merge; both pass.

## Open issues
None.

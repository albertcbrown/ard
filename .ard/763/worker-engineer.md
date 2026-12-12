---
role: engineer
status: done
attempt: 1
---
Reorders view 2 of the command center so Waiting on you comes first, and splits Intake into stacked Scanners and Triage boxes with their own counts and countdowns. `n` runs the selected scanner or wakes triage. This round merged main into the branch.

## Changes
- internal/ui (stages, keys, view): column reorder, Scanners/Triage split, `splitHeights`, narrow strip entries, `n` on intake cards, footer and help text.
- internal/ui tests and stages goldens: updated for the new layout.
- docs/proposal.md: view 2 text describes the new layout.

## Conflicts
- docs/proposal.md: both sides edited the view 1 and view 2 bullets. Kept main's view 1 bullet (Jobs box) and the branch's view 2 bullet.

## Testing
Ran `go build ./...` and `go test ./internal/ui/ ./internal/snapshot/` after the merge. Both pass.

## Open issues
None.

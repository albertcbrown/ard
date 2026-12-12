---
role: engineer
status: done
attempt: 1
---
Reworks command center view 2: columns now start with Waiting on you, and Intake is split into stacked Scanners and Triage boxes with their own counts and countdowns, a shared j/k list, an `n` run-now key and a split narrow strip. This round merges main into the branch and resolves the one conflict.

## Changes
- internal/ui/stages.go, keys.go, view.go and stages tests and goldens: view 2 column order, split Intake, `n` key, narrow strip, footer and help text (unchanged this round).
- docs/proposal.md: the view 2 line keeps this branch's wording; the view 1 line takes main's new text (Next tick box).

## Conflicts
- docs/proposal.md: both sides edited the adjacent view 1 and view 2 lines. Kept main's view 1 line and the branch's view 2 line, and removed all markers.

## Testing
After the merge, `go build ./...` and `go test ./internal/ui/ ./internal/servecmd/` pass. The docs fix came after that run and touches only the docs file.

## Open issues
None.

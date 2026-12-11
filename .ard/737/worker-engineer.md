---
role: engineer
status: done
attempt: 1
---
Renders each loop in the Command center's Next tick box as one table line (name, live countdown, every) instead of a bar, with a countdown that advances each second. Main has been merged in and the one conflict resolved.

## Changes
- internal/ui/dashboard.go, eta.go and related UI files: one-line-per-loop layout shared with the scanner table, shared countdown formatter, bar glyphs removed.
- internal/ui tests and goldens: new and regenerated tests for the formatter, layout bands and countdown.
- docs/proposal.md: describes the new loop table.

## Testing
Ran `go build ./...`, `go vet ./internal/ui/` and `go test ./internal/ui/` after the merge; all pass.

## Conflicts
- internal/ui/ui_test.go: both sides changed `model()`'s `m.now` setup in the same way (a closure over the snapshot's TakenAt). Kept main's version (a captured `taken` variable) and dropped the duplicate.

## Open issues
None.

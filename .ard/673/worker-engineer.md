---
role: engineer
status: done
attempt: 1
---
Adds the Timeline view (view 4): next-tick diamonds, a pod Gantt, an 8h limits/budget horizon, and the Jobs and Not-workable panels, with an ASCII fallback for non-UTF-8 locales. Main's master-detail view (view 3) is now merged in.

## Changes
- `internal/ui/timeline.go`, `timeline_test.go`, `testdata/timeline-*.golden`: the Timeline view and its tests.
- `internal/ui/keys.go`, `view.go`: j/k/enter/esc on view 4 and the `renderBody` branch.
- `internal/ui/model.go`: new fields `tlSel`, `tlWhy`, `env`.

## Conflicts
- `internal/ui/model.go`: both sides added Model fields; kept both sets (`tlSel`, `tlWhy`, `env` and `ascii`, `tab`, `focusDetail`).
- `internal/ui/timeline.go` (a compile clash, not a marker conflict): main's `masterdetail.go` also declares `redStyle`, `yellowStyle`, `blueStyle`, `greenStyle` and `glyphs`. I removed the duplicate style vars so the shared ones are used, and renamed the timeline helper `glyphs` to `tlGlyphSet`.

## Testing
After the merge, `go vet ./internal/ui` and `go test ./internal/ui` pass. A full `go test ./...` timed out in this environment, so it was not completed. No markers remain.

## Open issues
- The Gantt has no CI or merger rows and no "done" history, because the snapshot has no data for them.
- The Digest row is omitted for the same reason.

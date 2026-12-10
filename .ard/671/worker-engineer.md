---
role: engineer
status: done
attempt: 1
---
Adds view 2, a six-stage board (triage, waiting on you, work, review, merge/CI, done) with wide, two-column and narrow layouts, h/l/j/k/enter keys and an ASCII fallback. This round merges main (which added the timeline view 4) into the branch.

## Changes
- internal/ui/stages.go, stages_render.go, glyph.go, stages_test.go and goldens: the stage board (unchanged apart from the rename below).
- internal/ui/model.go, keys.go, view.go: view 2 state, key handling and render switch.
- Existing tests (ui_test.go, open_test.go, detail_test.go): the "shared body" view is now 5, since views 2 and 4 have their own bodies.

## Conflicts
- internal/ui/keys.go: kept both the view 2 `stageKey` hook and main's view 4 timeline key block.
- internal/ui/model.go: kept both sides' fields (the duplicate `ascii` field is declared once) and both `clampStage` and `tlMove` in the snapshot handler.
- internal/ui/stages.go: my `sideBySide` clashed with main's helper in timeline.go; renamed mine to `stageRow`.

## Testing
`go vet ./internal/ui`, `gofmt -l internal/ui` clean; `go test ./internal/ui` passes. The full `make lint test` was not rerun.

## Open issues
- Earlier review findings (dead `utf8Locale` in glyph.go, weak breakpoint assertions and the untested colBox scroll path in stages_test.go, the "Done · today" title) were not addressed in this conflict round.

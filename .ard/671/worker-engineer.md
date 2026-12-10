---
role: engineer
status: done
attempt: 1
---
Adds view 2 ("Stages"): a six-column pipeline board (Intake, You, Work, Review, Merge, Done) with width breakpoints, h/l/j/k/enter navigation, ASCII fallback and goldens. Main was merged in; this round resolves the conflicts with the master-detail view (view 3).

## Changes
- internal/ui/stages.go, stages_render.go, glyph.go: stage data model, rendering and glyph helpers. The stage mark style map is renamed `stageMarkStyle` because main added a `markStyle` function.
- internal/ui/model.go, view.go, keys.go: focus fields, view 2 key handling and footer, and a Render switch with view 2 and view 3 branches.
- Tests and goldens: stages tests and goldens next to main's master-detail ones.

## Testing
`go vet ./internal/ui` and `go test ./internal/ui` pass after the merge, goldens included. gofmt is clean.

## Conflicts
- internal/ui/model.go: both sides set `ascii` in `New` and declared the field. Kept main's `asciiFromEnv()` and a single field.
- internal/ui/view.go (footer): kept the `defaultFooter` constant and added main's view 3 footer override. The view 2 footer logic still applies after it.
- internal/ui/view.go (Render): view 2 uses `renderStages`, else view 3 uses `renderMasterDetail`, else `renderBody`.

## Open issues
- `glyph.go` `utf8Locale` now duplicates main's `asciiFromEnv`. Only `glyph` is still used by view 2. A later cleanup could unify them.
- The reviewer's non-blocking notes (dead `&& false` assertion in stages_test.go, scroll branch of colBox, "host" label for queued cards) are not addressed in this round.

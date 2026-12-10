---
role: engineer
status: done
attempt: 1
---
Adds view 2, "Pipeline by stage", to the `ard serve` UI: six stage columns built from the existing snapshot, each with its loop countdown and cards showing state, progress, ETA and live cost. It has a wide, a two-column and a narrow stage-strip layout, with `h`/`l`/`j`/`k`/`enter` keys.

## Changes
- `internal/ui/stages.go` (new): `buildStages` sorts running jobs, queued work, the approval queue, needs-you items, PR holds, blocked open issues and done issues into six columns. It also holds the renderer (140+ columns wide, 100-139 two-column stack, below 100 a strip plus the focused stage) and the view-2 key handling. `a` and `o` act on the focused card's issue; `a` still uses the confirm flow.
- `internal/ui/glyph.go` (new): UTF-8 locale check and ASCII fallback helper. `Model.ascii` is set in `New` from the locale.
- `model.go`, `keys.go`, `view.go`: the focus fields (stage, card, detail), a view-2 hook in `handleKey` and `Render`, and a view-2 footer.
- `stages_test.go` and `testdata/stages-*.golden`: goldens at 80x24, 120x40 and 160x45 with idle and busy fixtures, plus breakpoint, key, ASCII, hostile-text and edge tests.

## Testing
`go vet`, `gofmt -l` and `go test ./internal/ui/... ./internal/snapshot/...` pass. `make lint test` timed out here (2 min), so the full repo suite was not run.

## Open issues
- Merge·CI cards come from PR holds only, and Done cards from issues whose last job is done; the snapshot has no explicit stage, so this mapping is a judgement call.
- The Events and Jobs panels in the issue's frames are shared frame content and are not drawn here. Frame header and spend rows are the existing ones.
- Existing `viewNames` labels view 2 "Pods"; I did not rename it as that belongs to the frame issue.
- The two-column layout shows cards only as far as the band height allows.

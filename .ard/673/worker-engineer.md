---
role: engineer
status: done
attempt: 1
---
Adds view 4, the Timeline, to the `ard serve` UI: tick diamonds per loop, a pod Gantt against a `now` line, and an 8-hour horizon of limit and budget resets and paused-work resume times, plus a Jobs and Not-workable list. It uses only data the snapshot already carries.

## Changes
- `internal/ui/timeline.go` (new): `renderTimeline`, three layouts (>=140 wide, 100-139 stack, <100 narrow), ASCII glyph fallback when the locale (LC_ALL, LC_CTYPE, LANG) is not UTF-8, and status marks that always carry a word (`! blocked`, `? approval`, `~ waiting`, `● running`). Every row goes through `fit`; external text through `Clean`/`Trunc`.
- `internal/ui/view.go`: `renderBody` returns `renderTimeline` on view 4; other views are unchanged.
- `internal/ui/keys.go`, `model.go`: on view 4, `j`/`k` move the Not-workable selection (clamped), `enter` toggles a why line, `esc` closes it. New fields `tlSel`, `tlWhy`, and an injectable `env` lookup.
- `internal/ui/timeline_test.go` and six `testdata/timeline-{idle,busy}-*.golden` files: 80x24, 120x40, 160x45.

## Testing
Ran `go test ./internal/ui`, `go vet`, `gofmt -l`: all pass. Tests: goldens with `checkFrame`, breakpoints at 99/100/139/140, ASCII fallback, keys (view 3 unchanged), status marks, and edge cases (zero `NextAt`, empty snapshot, reset beyond 8h, CJK titles, `Pool.Max` 0 and 16, huge or negative elapsed, 20x8 and 19x7 terminals).

## Open issues
- The snapshot has no CI or merger projection, "done" history, tick interval or digest data, so the Gantt has no merger or CI rows, `+ done` appears only in the legend, each loop shows only its next diamond, and the digest row is left out.
- The `W: wake all now` hint is shown, but no `W` key exists yet, as the plan says.
- Pods beyond 3 (narrow), 5 (stack) or 8 (wide) are summarised as "more pods".
- In the 80x24 frame the Not-workable list gets few rows, so a selection far down may be off-screen.

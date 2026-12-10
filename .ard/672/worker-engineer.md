---
role: engineer
status: done
attempt: 1
---
Adds the master-detail view (view 3, the default) to the `ard serve` UI: a grouped issue list with Running and countdown bars, a tabbed detail pane, three width layouts and an ASCII glyph fallback.

## Changes
- `internal/ui/masterdetail.go` (new): grouped rows (blocked `!`, approve `?`, waiting `~`/running `●`, done `+`), wide (>=140), stack (100-139) and narrow (<100) layouts, detail tabs Why/Plan/Jobs/Log/Labels, ASCII fallback when the locale is not UTF-8. Every row goes through `fit`.
- `model.go`: `ascii`, `tab` and `focusDetail` fields; `ascii` is read from the environment once in `New`, so `Render` stays pure.
- `keys.go`: `a`, `o`, `j`/`k` use the grouped rows in view 3 (`Model.sel`); `enter` focuses the detail (full-screen on narrow); `esc` returns; `[` and `]` change the detail tab.
- `view.go`: view 3 calls the new renderer (the approve confirm overlay still uses the shared body); footer and help list the new keys.
- Tests: new `masterdetail_test.go` with idle and busy goldens at 80x24, 120x40 and 160x45, grouping, keys, breakpoints, ASCII, edge sizes and env tests. Existing goldens regenerated.

## Testing
`go test ./internal/ui ./internal/snapshot ./cmd/...` pass; `go vet ./internal/ui` clean. The full `go test ./...` and `make lint` timed out in this sandbox, so they were not run to completion. Existing tests that checked the shared body (idle line, open issue titles, events panel, row padding) now select view 1. `TestEscapesInert` no longer treats byte 0x9b as a control (it occurs inside the `┛` glyph). Approve tests select row 0, because the queued row sorts first.

## Open issues
- Snapshot has no text of ard's last PR comment, so Why shows the blocking reason and its clear action; the `ard said` block is absent.
- `R` (re-run) and `l` (log) have no action, so they are not shown. Detail tabs use `[`/`]` since `tab` switches views.
- View 3 no longer shows Idle, Needs-you, pause and error lines that the shared body showed; they remain in views 1, 2, 4 and 5.
- Waiting rows come from open issues without a block; PR holds are not listed. The footer is shortened (no `+/-`) to fit 100 columns; help has them.
- Docs were not changed; the keys are in the in-app help.

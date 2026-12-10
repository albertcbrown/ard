---
role: engineer
status: done
attempt: 1
---
Adds view 1, the Dashboard, to the `ard serve` UI as a pure renderer (Issues, detail, Running, Jobs, Budget, Next tick and Recent events panels, with wide, two-column and narrow layouts and an ASCII fallback). This round resolves the merge with main, which added view 3 (master-detail).

## Changes
- `internal/ui/dashboard.go`, `dashboard_test.go`, dashboard goldens: the view 1 renderer and its tests. Helpers renamed (`dashGlyphs`, `dashBox`, `dashBar`) to avoid clashing with view 3's; shared colour styles and `asciiFromEnv`/`ascii` field are now main's.
- `view.go`: dispatches view 1 to the dashboard and view 3 to master-detail.
- `keys.go`: `a`/`o` use `m.sel()`; `enter`/`esc` handle both the view 1 detail and the view 3 detail focus; `[`/`]` kept from main.
- `masterdetail.go`: `rows()` on views other than 3 now follows `issueNumbers()` so view 1 selection maps to the rows shown.
- `model.go`: kept main's `New` and fields; removed the duplicate `ascii` field.
- `open_test.go`, `ui_test.go`: tests of the shared body now use view 2, since views 1 and 3 have their own renderers.

## Conflicts
- `keys.go`: kept both sides: main's `sel()`-based `a`/`o`, view 3 keys, plus the view 1 `enter`/`esc`.
- `model.go`: took main's `New` (default view 3, `asciiFromEnv`).
- `view.go`: both dispatches, view 1 then view 3.

## Testing
`go test ./internal/ui` passes after the merge; `go build ./...` and gofmt are clean. Three tests that selected view 1 for the shared body failed after the merge and now select view 2.

## Open issues
- Low reviewer findings from the earlier round are not addressed here: a vacuous assertion in `dashboard_test.go`, and the `·` in panel titles in ASCII mode.
- `make lint` was not rerun; it failed earlier on an unrelated testdata file.

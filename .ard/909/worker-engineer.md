---
role: engineer
status: done
attempt: 1
---
Adds full screen (`f`) to the shared log preferences, so the log fills the whole body on view 3 (usable below 100 columns), the job page file view and the scanner run log. View 3's geometry now has one source of truth, and `esc` leaves full screen first.

## Changes
- internal/keymap: new `full_screen` action (`f`) in the log scope.
- internal/ui/logview.go: `logPrefs.full`, `toggleFull`, the indicator shows `FullScreen:On`, `f` handled with the wrap actions.
- internal/ui/masterdetail.go, logtab.go: `mdLayoutFor` is used by both `renderMasterDetail` and `logWidthRows`. In full mode only the detail box is drawn. `f` and `esc` work on view 3 even when there is no log pane.
- internal/ui/jobpage.go, scannerpage.go, view.go: full screen drops the two header rows and gives the file/log box the whole body (`Model.fileRows`). `esc` leaves full screen before going back. Hints and help list `f`.
- docs/proposal.md, docs/site/keys.md: document `f`, the esc order and the layout.
- Tests: new fullscreen_test.go (goldens at 80x24, 120x40, 160x40 on view 3, plus scanner and job page; esc order; shared state; layout; tiny terminal). Existing goldens regenerated for the new hint text and help rows.

## Testing
`go test ./internal/ui ./internal/keymap ./internal/docscheck` passes, and gofmt/go vet are clean for the changed packages. `make lint test` and the full `./internal/...` run timed out in this environment, so I did not run them to completion.

## Open issues
- The in-pane view 3 hint line is cut at 80 columns, so `f full` is not visible there; help and the page footers show it.
- The `esc` order has a comment where typing and the filter go (part 4).
- Full screen is kept in the shared state when leaving the Log tab, and the normal layout shows on other tabs.

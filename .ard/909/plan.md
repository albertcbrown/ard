# Plan for #909

## Implementation

### Steps
1. `internal/keymap/keymap.go` (~l.117–126): register `sc(ScreenLog, "full_screen", "toggle full screen of the log", "f")` beside `wrap`. Reason: the `log` scope is where parts 1–2 put log actions; `f` is not bound in `ScreenMasterDetail`, `ScreenJob` or `ScreenScanner` (it is only `state_next` on `ScreenIssueList`, which the log never shares). Run `internal/keymap` tests (`Validate`) to confirm no clash. Add `"full_screen"` to the action list in `logAct` (`internal/ui/logview.go:~236`).
2. `internal/ui/logview.go`: extend `logPrefs` (l.38) to `struct{ wrap wrapMode; full bool }` and add `func (p *logPrefs) toggleFull()`. In `logViewport.indicator` (l.216) replace `item("FullScreen", false)` with `item("FullScreen", p.full)` and fix the comment. Extend `wrapAct` (l.~297) (or add `fullAct`) to handle `"full_screen"`: toggle `m.logPrefs.full`, return true. The state is shared, so the job and scanner pages and view 3 all use it.
3. One layout source of truth: add new `func (m Model) logLayout() (listW, logW, bodyH, rows int, full bool)` / or a small struct `mdLayout{mode wide|stack|narrow|full, listW, listH, detailW, detailH}` in `internal/ui/masterdetail.go`, computed from `(m.width, bodyH, m.logPrefs.full && m.tab is Log)` with `wideFrom` and `stackFrom`. Both `renderMasterDetail` (l.543, its `switch w >= wideFrom / stackFrom` maths) and `logWidthRows` (`logtab.go:303`) read it; delete the copied arithmetic in `logWidthRows`. Full-screen mode: the detail box takes `w x bodyH` and the list/running boxes are not drawn; the log rows are `bodyH-2-2-1` as before. Keep the row result identical for the non-full modes (existing tests in `logtab_test.go`, `wrap_test.go`, `keys_remap_test.go:326` use `logWidthRows` and must stay green).
4. `internal/ui/masterdetail.go` `renderMasterDetail`: when the layout is full, return only the detail box (title as today) so the Log tab fills the body at 80 columns, where `logWidthRows` formerly returned 0 rows. `logKeyPress` (`logtab.go:~425`) then works at <100 columns when full is on. Full screen applies only while `m.logActive()`; leaving the Log tab (`[`/`]`) shows the normal layout but keeps the pref (shared state, spec).
5. Job and scanner pages: `jobKey` (`jobpage.go:177`) and `scannerKey` (`scannerpage.go:239`) already route `logAct` keys to the viewport, so step 2 gives them `f`. In `jobFileLines` (`jobpage.go:~365`) and `runLogView` (`scannerpage.go:~440`), when `m.logPrefs.full`, drop the page header/summary rows and give the file box the whole body (`fileRows` (`jobpage.go:264`, `max(h-3-2-1,1)`) must use the same single layout: change it to take the full flag, or add `m.fileRows()`, and update callers in `jobpage.go`, `scannerpage.go`, logview tests). Reason: "full screen on the job and scanner pages".
6. `esc` order (`internal/ui/keys.go` `back` at ~l.188/275/355, `jobKey` l.189, `scannerKey` l.251): add a helper `func (m *Model) leaveFull() bool` that clears `logPrefs.full` and reports it was set. Call it first on `back` when the log is the focus: view 3 Log tab (before the existing back handling in the view 3 path), job page in `m.jobView`, scanner page in `m.scLog`. Typing and active filter do not exist yet (part 4); leave a comment saying the filter goes before full screen. If full is on but the file/log view is not showing, `esc` follows the normal path (do not swallow).
7. Hints: `mdFooter` (`masterdetail.go:~625`) add `{full_screen} full` only when it fits the 80-cell budget (drop it first when over); `hints()` (l.~530), `pageHint` strings in `jobpage.go:293–298` and `scannerpage.go:335–343`, and `help.go:18` list `f full screen`. Update any help goldens and `help_test.go` / `keyliterals_test.go` expectations.
8. `docs/proposal.md` (lines ~593, 596 and the scanner page paragraph): describe `f`, the indicator showing `FullScreen:On`, below-100-column use, the `esc` order so far, and remove "FullScreen stays off until a later part". Also update `docs/site/keys.md` (now on main) for the log keys; `internal/docscheck` may enforce key lists, so run it via `make test`.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/ui ./internal/keymap`). Goldens use the existing `goldenFile` helper with `-update`; no network.
- `TestFullScreenGolden` view 3 Log tab: 80x24, 120x40, 160x40, full on; expect the issue list hidden, log across the width, indicator `FullScreen:On` (new goldens in `internal/ui/testdata`, in a new `fullscreen_test.go`).
- Job page file view full at 80x24 and 120x40; scanner run log full at 80x24 and 120x40 (goldens).
- `f` toggles `logPrefs.full` from each of the three views and the state is shared (set on view 3, see it on the job page).
- `esc` with full on leaves full first and stays on the same view/file; a second `esc` goes back as before (view 3 job file/log, job page file → issue detail, scanner log → run list).
- `logWidthRows` at 80 cols: 0 rows when not full, >0 when full; at 100, 120, 160 unchanged vs. before (regression); `renderMasterDetail` and `logWidthRows` agree (test: log pane rows from the frame equal `logWidthRows`).
- Log keys (`s`, `w`, `v`, scrolling) work at 80 cols when full.
- `f` outside the Log tab on view 3 is not swallowed; `t`, `j`, `k` unchanged.
- Keymap `Validate` passes with the new action; help/footer width ≤ 80 cells.
- Edge: tiny terminal (18x8) does not panic; leaving the Log tab while full is on.

### Risk
Medium. Touches the view 3 layout path used by every frame and key dispatch (`keys.go`), and shared `logPrefs`; no migrations, security or concurrency impact. No protected paths expected (internal/ui, internal/keymap, docs/proposal.md); check `merge.protected_paths` for docs/proposal.md.

### Size
M to L (roughly 250–500 changed lines, goldens included). Files: internal/keymap/keymap.go, internal/ui/logview.go, logtab.go, masterdetail.go, keys.go, jobpage.go, scannerpage.go, help.go, new fullscreen_test.go, testdata goldens, docs/proposal.md.

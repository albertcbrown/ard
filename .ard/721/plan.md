# Plan for #721

## Implementation

### Steps

1. `internal/ui/model.go`: remove `expand bool`. Add (new) `focus dashBox` (type `dashBoxID int`, consts `boxIssues, boxSelected, boxRunning, boxJobs, boxLimits, boxTick, boxEvents`), per-box selections `boxSel [7]int`, and a navigation stack `dashNav []dashNavEntry{focus dashBoxID; boxSel [7]int; selected int}` (new). Zero value `boxIssues` keeps the current default (Issues focused, heavy border).
2. `internal/ui/dashboard.go` (new): `dashOrder(width int) []dashBoxID` returns the reading-order list of boxes the layout at that width draws, using `dashStackWidth`/`dashWideWidth`. Order: Issues, Selected, Running, Jobs, Budget & limits, Next tick, Recent events. The narrow layout (< dashStackWidth) does not draw Selected, Jobs, or the Recent events box (only an event strip), so they are dropped there. Also check `vsplit`, which can drop a panel under 3 rows; make `renderDashboard` record which boxes were actually drawn, or compute the same heights in a helper shared with it, so that focus skips them. Keep one source of truth to avoid drift.
3. `internal/ui/dashboard.go`: replace every `m.expand` use. Narrow layout always shows Issues; wide layouts use the non-expanded split heights (`mainH*3/10`, `28/100`). `dashBox` calls pass `heavy = (m.focus == box)` for all seven boxes (Issues no longer hard-coded true). Update hints: Selected's right label becomes "enter: open"; Issues "j/k  enter". Rendering of per-box selection: add a cursor (`g.cur`) and `selStyle` on the selected row in Running (`runningRows`), Jobs (`jobsRows`) and Events (`eventRows`), as `issuesRows` does. Selected box has no rows to select; `j/k` there moves the Issues selection (same issue).
4. `internal/ui/keys.go` (view 1 only, before the generic switch): `left`/`right` (and `h`/`l` is NOT used; view 2 owns them, and `l` is the full log) move `m.focus` through `dashOrder(m.width)`, wrapping; if the current focus is not in the list (resize), snap to the first. `j/k/up/down`: Issues/Selected move `m.selected` via `m.move`; Running, Jobs and Events move `boxSel[box]`, clamped to the list length (Events indexes the newest-first rows). Limits/Tick ignore them. `enter`: Issues/Selected `m.openDetail(m.sel())`; Running/Jobs `openDetail(snap.Running[i].Issue)` (no-op when Issue is 0, a scan job; footer says "no issue for this job"); Events: new helper `eventIssue(e snapshot.Event) int` parsing `issue=N` / `issue_number=N` from `Attrs` (check actual attr key used by events in `internal/controller` with grep before coding), 0 when absent; Limits/Tick: set `m.status` to "nothing to open here" (shown in the footer). Before `openDetail`, push the navigation entry (focus, boxSel, selected) onto `dashNav`. Mark the Running/Jobs enter as interim (comment referencing part 3). Remove the view-1 `m.expand = true` branch of `enter` and `m.expand = false` in `esc`. `esc` on view 1 pops `dashNav`, restoring focus and selections; `closeDetail` (`detail.go`) calls that pop so returning from the drill-in restores focus. Clamp the restored selections against the current snapshot.
5. `internal/ui/view.go`: `helpText` navigate section: add `left/right` (view 1: move focus between boxes), `enter` (view 1: open the focused box's selection), adjust the `esc` line. Update `defaultFooter` and `footer()` to include "←/→ box" and "enter open" for view 1; when focus is Limits/Tick show "enter: nothing here".
6. Tests (see Test plan); regenerate affected goldens with `go test ./internal/ui -update` and review the diff: only help and view-1 frames and the Selected label should change.
7. `docs/proposal.md`: replace the last sentence of the "Command center, view 1 (dashboard)" bullet (`j`/`k` move the selection, `enter` expands ... `esc` closes it) with the new keys: left/right move focus (heavy border, wraps, skips boxes the layout drops), `j`/`k` move the selection in the focused box, `enter` drills in, `esc` returns with focus and selection restored. Also fix the Keys line in Observability if it implies enter expands.

### Network inputs
None.

### Test plan
Run `make lint test` (targeted: `go test ./internal/ui`).
- `TestDashFocusOrder` (`dashboard_test.go`): width 160, 120, 80 → expected `dashOrder` lists (seven boxes; seven minus dropped boxes at 80).
- `TestDashFocusWrap`: right from last → first; left from first → last, via `press`.
- `TestDashFocusSkipsDropped`: at 80x24 right never lands on a dropped box; a short height where `vsplit` drops a panel skips it; resize while focused on a dropped box snaps to a drawn one.
- `TestDashEnterTargets` (table): Issues, Selected → detail open on the selected issue; Running, Jobs → the job's issue; scan job (Issue 0) → no detail, footer text; Events with and without an issue attr; Limits, Tick → no detail and footer "nothing".
- `TestDashEscRestores`: move focus to Jobs, select row 1, enter, esc → focus, `boxSel`, `selected` equal the originals; esc with an empty stack is a no-op. Also a snapshot shrinking between enter and esc stays clamped.
- Replace the `m.expand` assertions in `TestDashboardKeys` (`dashboard_test.go` ~178-200) and `calm_test.go` is unaffected (view 5).
- Golden frames: each of the seven boxes focused at 120x40 and 80x24 (`dashboard-focus-<box>-<WxH>.golden`; at 80x24 only boxes that layout draws) plus `checkFrame` exactness at 160x45 and 18x8.
- Edge: empty snapshot (no rows) with every focus; ASCII mode heavy border; untrusted event text is still passed through `Clean`.

### Risk
Low to medium. UI only, in `internal/ui`; no protected paths (`.github/`, `.ard/config.yaml`, scanners) and no public interfaces. Risks: the "drawn boxes" list must match the layout or focus lands on an invisible box; the esc stack interacts with `openDetail`/`closeDetail` (`back` struct) used by views 2-5; `eventIssue` parses agent-adjacent text, so only digits are accepted. Many goldens change.

### Size
M to L (roughly 300-500 changed lines including goldens' sources, excluding golden data). Files: `internal/ui/model.go`, `dashboard.go`, `keys.go`, `detail.go`, `view.go`, `dashboard_test.go`, `ui_test.go` (help golden), new goldens under `internal/ui/testdata/`, `docs/proposal.md`.

# Plan for #670

## Implementation

### Steps
1. New `internal/ui/dashboard.go`: `func renderDashboard(m Model, bodyH int) []string`, a pure renderer for view 1 (new). Panels are built as bordered boxes (new helper `box(title, right string, rows []string, w, h int, heavy bool) []string`, each row through the existing `fit`, heavy `┏┓` for the focused Issues panel and light `┌┐` for the others). Layout is chosen by `m.width`: >=140 wide (three columns: Issues+detail left, Running/Jobs/Budget middle, Next tick right, Recent events full width below), 100..139 two-column stack, <100 narrow (Issues + Next tick, Running + Limits, 2 event rows). All data comes from `m.snap`: `Open`, `Queue`, `NeedsYou`, `Idle`, `PRHolds`, `Pool`, `Queued`, `Running`, `Spend` (Today/Session/Roles), `Limits.Windows`, `Paused`, `Ticks` (`TickView.NextAt`), `Events`. Every external string goes through `Clean`/`Trunc` as elsewhere in `view.go`.
2. In `dashboard.go`: marks and colours (new `markFor(o snapshot.OpenIssue) (glyph string, style lipgloss.Style)`): `!` blocked red, `?` needs approval yellow, `~` waiting blue, `●` running green, `+` done dim. The glyph is always shown plus a text reason column, so colour is never the only signal. Add an ASCII fallback (new `asciiOnly()` reading `LC_ALL`/`LC_CTYPE`/`LANG`; not UTF-8 means `*`/`#`/`=`/`-` for `●`, `▰▱`, `█░`, `▸`, box drawing as `+-|`). Put it in the Model as a field set by `New` (not read inside `Render`, which must stay pure) so tests can set it.
3. Countdown bars: new `tickBar(t snapshot.TickView, every time.Duration, now time.Time, w int) string` using `TickView.NextAt`; fill grows as the tick approaches, a past-due loop shows `due` in yellow, `Active` shows running. Reuse the existing `countdown` helper in `view.go` for the time text.
4. `internal/ui/view.go` `renderBody`/`Render`: dispatch `m.view == 1` to `renderDashboard`; views 2..5 keep the shared body. Reconcile `viewNames` in `internal/ui/model.go` so index 1 reads "Dashboard" (today it lists Stages first and Dashboard fifth; follow #664's numbering and update `TestFrameBrandAndView` and `TestViewAndRedrawKeys` accordingly). Do not change the default view unless #664 says so; flag in the PR.
5. `internal/ui/keys.go`: `j`/`k` already call `move`; make selection index over the rows the Issues panel shows (running and queued first, then needs-you, waiting, done) rather than `snap.Issues`, or map between them. `enter` (new case) on view 1 opens an in-view detail for the selected issue (the "why / you do / cost" block already shown as the bottom-left panel; full detail is another slice, so `enter` toggles a `detail bool` on Model that expands that panel; `esc` closes). Other keys (`a`, `o`, `p`, `+/-`, `W`, `/`, `l`) stay as the frame issue wired them; `W`, `/` and `l` are only shown as hints in panel titles and the footer (not implemented here). Add them to the footer only if they are wired.
6. Fixtures and goldens in `internal/ui/ui_test.go` + `internal/ui/dashboard_test.go` (new): `idleFixture()` and `busyFixture()` snapshots; goldens `testdata/dashboard-{idle,busy}-{80x24,120x40,160x45}.golden`, generated with `go test ./internal/ui -run Dashboard -update` and read through before committing. Existing goldens for other views must not change.
7. Docs: add one short paragraph on the dashboard view and its breakpoints to the command center docs under `docs/` (find with `grep -rl "command center" docs`); no `.github` or `.ard` changes.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/ui/...`).
- `TestDashboardGolden`: idle and busy fixtures at 80x24, 120x40, 160x45 compared to goldens, each through `checkFrame` (exact rows, exact width per row, no line breaks).
- `TestDashboardBreakpoints`: widths 99, 100, 139, 140 pick narrow, two-column, two-column, wide layouts (assert on a panel title unique to each).
- `TestDashboardMarks`: blocked, needs approval, waiting, running and done each render the right glyph and the reason text; with a no-colour renderer the marks are still distinguishable.
- `TestDashboardASCIIFallback`: with `LANG=C` no ambiguous-width glyph appears (only ASCII) and `checkFrame` still passes.
- `TestDashboardKeys`: `j`/`k` move and clamp at both ends, selection survives a snapshot refresh, `enter` opens and `esc` closes the detail, `enter` with no issues is a no-op.
- `TestDashboardHostileText`: the existing `stress` fixture (CJK/emoji, 500-character titles, escape bytes) keeps every row at exact width.
- Edge: empty snapshot, zero-width bars, a loop past due (`due`), pool over max (draining), nil costs (`n/a`), 18x8 shows "terminal too small" or degrades without panic.
- Regression: existing goldens and `TestViewAndRedrawKeys` still pass (other views unchanged).

### Risk
Low to medium. UI-only change, read-only, no GitHub effects, no migrations, no protected paths (`.github/`, `.ard/config.yaml`, scanners, triage, workers, reviewers are untouched). The risks are row-width bugs with wide or ambiguous glyphs (mitigated by `fit` and `checkFrame`) and selection index mismatch between `snap.Issues` and the displayed rows, which `a` and `o` also use.

### Size
L (roughly 900 to 1,400 changed lines, most of them golden files). Files: `internal/ui/dashboard.go` (new), `internal/ui/dashboard_test.go` (new), `internal/ui/view.go`, `internal/ui/keys.go`, `internal/ui/model.go`, `internal/ui/ui_test.go`, `internal/ui/testdata/dashboard-*.golden` (new, 6), one file under `docs/`. Under the default 3,000-line block limit; above 2,000 it would only carry a large-change note.

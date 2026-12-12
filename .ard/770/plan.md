# Plan for #770

## Implementation

### Steps

1. `internal/ui/help.go`: add `dashHelp() []helpSection` (new) and make `helpFor(view)` return it for `view == 1`, next to the existing view 2 branch (`view != 2` becomes a switch). Sections, in plain words, same style as view 2 (two-space indent, a short intro section with no title):
   - Intro: "Dashboard (view 1): boxes of the whole run. Keys act on the selected issue. Anything that changes GitHub asks first."
   - **Move**: `left/right` previous/next box (focus wraps, skips boxes the layout hides; this is box focus, not a stage column as in view 2); `j/k down/up` move inside the focused box (Issues, Running, Recent events, Next tick; Budget and Jobs have no rows).
   - **Look**: `enter` open the focused box's pick (issue, running job's issue, event's issue; scanner row opens the scanner page; Jobs and Budget have nothing to open); `esc` back to where you were (focus and selection restored); `o` open the selected issue in the browser (needs a selected issue). Do not list `w`: it does nothing here.
   - **Change the issue (asks y/N)** (all need a selected issue, the Issues/Selected box pick): `h`, `H`, `t` (failed issues only), `a` (plan waiting for approval only).
   - **Filter**: no key works on view 1 today (#780 and #744 add f and /). Per "no key that does nothing", omit the group; leave a `// #744/#780 add Filter here` comment. Record in the PR that the issue's "Filter" group is empty.
   - **Run**: `n` in the Next tick box: wake the selected loop now; on the scanners row wakes it (runs due scanners); on a scanner row asks y/N and forces it. Mark "Next tick box only".
   - **Other** (everywhere): `1-5 tab/shift+tab` switch view, `c` config, `p` pause/unpause, `+/-` job slots (`=` and `_` also work; not listed, same as view 2), `r`/`ctrl+l` redraw, `q` quit, `ctrl+c` stop now, `?`/`esc` close help.
   Mark selection-dependent keys "(needs a selected issue)". Differences from view 2 to state in the rows: left/right = box not stage; `n` only in the Next tick box and not per column; `R` reload is not available here; `w` absent.
2. `internal/ui/view.go` `footer()` (the `m.view == 1` block, lines ~162-183): replace the `strings.Replace(... "j/k select" ...)` result for view 1 with a new `func (m Model) dashFooter() string` (new, in `dashfocus.go`). Parts: `←/→ box`, `j/k move`, the existing context-dependent `open` text (`enter open`, `enter: nothing here`, `n run now`, scanner variants), `h human`/`H hold` only when `m.hold != nil`, `a approve` only when `m.approve != nil`, then `? all keys`. Cap at 4-5 keys plus `? all keys` and join with two spaces, as `stagesFooter` does; assert at most 80 cells. Keep the toast/status/confirm overrides after it. Note: line ~178 `strings.HasPrefix(footer, "1-5 views ...")` is for view 2 only; do not break it. Also keep views 3-5 on `defaultFooter`.
3. `internal/ui/help_test.go`: `TestHelpOtherViewsUnchanged` loop becomes `[]int{3, 4, 5}`. Add `TestHelpForViewOneGroups` (group titles Move, Look, Change the issue (asks y/N), Run, Other; no `[ / ]`, no `w`, no `R`).
4. `internal/ui/help_test.go`: add `TestDashKeyConsistency`, a table test against the real handler (`handleKey` via `press`, as `TestStagesKeyConsistency` does), on a fully wired view 1 model (hold, approve, runNow, open, scanners set; a fixture with an issue, a running job, events, a failed issue, a scanner row). Part A: each key the help names (`left right j k down up enter esc o h H t a n 1 2 3 4 5 tab shift+tab c p + - r q ?`) is tried in a state where it should work (n with `focus = boxTick`, t on a failed issue, a on a queued issue, esc after an enter drill-in) and must change `effectKey`-style state or return a cmd. Part B: every single-character key `a-z A-Z` plus `[ ] / w R f F` and punctuation that has an effect on view 1 in any focus (iterate boxes `boxIssues..boxEvents`) must be listed via `helpListsKey(helpLines(1), k)`; the only unlisted exceptions are the documented aliases `=`, `_` and `ctrl+l`. Reuse `helpListsKey`.
5. `internal/ui/help_test.go` or `dashboard_test.go`: add `TestDashFooterWidths` (widths 80, 120, 160; with and without hold/approve/runNow; focus on Issues, Limits, Tick scanner row): `ansi.StringWidth(footer) <= w`, contains `? all keys`, at most 5 keys before it.
6. Goldens: run `go test ./internal/ui -run 'Dashboard|Help|Golden' -update` (no network) and review the diff of `internal/ui/testdata/dashboard-*.golden` (footer line changes) and any view 1 help golden. Add a golden `dashboard-help-80x24.golden` and `dashboard-help-120x40.golden` (new) mirroring `stages-help-*.golden` (see how `stages_test.go` produces them). Check that `ui_test.go` TestGolden (default view 3) does not change; if it does, find out why before updating.
7. `docs/proposal.md`, command-center bullet (line ~573 and ~579): update the view 1 key description to say `?` shows help for view 1 only (Move, Look, Change the issue, Run, Other) and give the new footer (`←/→ box  j/k move  enter open  h human  H hold  a approve  ? all keys`, whatever step 2 produces); change the sentence "`?` shows help for view 2 only ... while the other views keep the shared help" to "views 1 and 2". Keep the edit to those sentences.
8. Run `make fmt lint test`. PR description: list the clashes with view 2 (left/right, `n`, `R` absent, `w` absent, `enter` on Tick scanner opens the scanner page) and say nothing was rebound; note that the Filter group is empty until #744/#780.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/ui/...`). No network.
- `TestHelpForViewOneGroups` (help_test.go): helpFor(1) titles as in step 1; no `[ / ]`, `w`, `R` rows.
- `TestHelpOtherViewsUnchanged` (help_test.go): views 3, 4, 5 still equal `helpText`.
- `TestDashKeyConsistency` (help_test.go): listed keys all work; every working key is listed. Edge cases: `n` outside the Tick box does nothing (must not be wrongly counted as working, run it in all focuses); `t` on a non-failed issue only toasts (counts as handled); `a` with no queued plan; `enter` on Budget/Jobs toasts or does nothing; a model without hold/approve/runNow.
- `TestDashFooterWidths`: width limits at 80/120/160, every focus, `? all keys` present.
- Golden tests: regenerated dashboard footer and view 1 help goldens; frame sizes still exact (`checkFrame`).
- Failure case: narrow terminal (80 cells) with all optional keys present must truncate by dropping the optional parts, never overflow.

### Risk
Low. UI-only text and footer; no protected paths (nothing under `.ard/` or `.github/`), no public interface, migration, security or concurrency change. Docs change is to `docs/proposal.md`. The main risk is a stale golden or the help listing drifting from the handler; the table test guards that. Note `internal/ui/help.go` is also edited by sibling issues #771-#777 and #780, so expect merge conflicts in `helpFor` (a switch eases this).

### Size
M. Files: `internal/ui/help.go`, `internal/ui/view.go`, `internal/ui/dashfocus.go`, `internal/ui/help_test.go`, `internal/ui/dashboard_test.go` (optional), `internal/ui/testdata/dashboard-*.golden` plus two new help goldens, `docs/proposal.md`. Golden churn may push the changed lines to a few hundred.

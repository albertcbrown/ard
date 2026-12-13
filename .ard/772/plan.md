# Plan for #772

## Implementation

### Steps

1. `internal/ui/help.go`: add `timelineHelp() []helpSection` (new) and return it from `helpFor(view)` for `view == 4`. `helpFor` on main is already a `switch` (views 1-3 and config done): add `case 4: return timelineHelp()` and update its doc comment. Same style as view 2 (two-space indent, untitled intro section). Inventory of keys that work on view 4 today (`internal/ui/keys.go` `handleKey`, view 4 block plus the fall-through switch):
   - Intro: "Timeline (view 4): what is running, what is due, and what cannot start. Keys act on the selected issue. Anything that changes GitHub asks first."
   - **Move**: `j/k  down/up` previous/next item in the Not workable list (`tlMove`).
   - **Look**: `enter` show or hide why the item is not workable (`tlWhy`; needs an item); `esc` hide it; `o` open an issue in the browser (needs a selection).
   - **Change the issue (asks y/N)**: `h`, `H`, `t` (failed issues only), `a` (plans waiting for approval only). Mark each "(needs a selection)".
   - **Filter**, **Run**: no key works on view 4 (`n`, `R`, `w`, `[ ]` are inert here). Omit both groups; leave a `// #744/#780 add Filter here` comment. Say in the PR that these groups are empty.
   - **Other**: `1-5 tab/shift+tab` views, `c` config, `p` pause, `+/-` slots (`=` `_` aliases unlisted), `r` / `ctrl+l` redraw, `q` quit, `ctrl+c` stop now, `?`/`esc` close help.
   - Real clash to state in the help rows and raise in the PR (do not rebind): `h H t a o` on view 4 go through `selectedIssue()` -> `sel()` (`masterdetail.go`), i.e. the row selected in the issue list (`m.selected`), NOT the highlighted Not-workable item (`m.tlSel`). Word the rows honestly (e.g. "acts on the issue selected in views 2/3, not the highlighted row") and list the fix (make `selectedIssue()` return `tlItems(m.snap)[m.tlSel].num` for view 4) as a proposal for the maintainer. Other differences from view 2: `enter` toggles an explanation here and does not open the issue page; no `w`, `n`, `R`, left/right.
2. `internal/ui/view.go` `footer()`: add `func (m Model) timelineFooter() string` (new, in `timeline.go`) and use it for `m.view == 4` next to the existing `m.mdFooter()` branch in `footer()` (view.go), before the toast/status/confirm overrides. Parts: `j/k move`, `enter why`, `h human` and `H hold` only when `m.hold != nil`, `a approve` only when `m.approve != nil`, `1-5 views`, then `? all keys`. At most 5 keys plus `? all keys`, at most 80 cells. Keep views 3 and 5 on their current footers and do not break the view 2 `HasPrefix` check.
3. `internal/ui/help_test.go`: `TestHelpOtherViewsUnchanged` loop `[]int{4, 5}` becomes `[]int{5}`. Add `TestHelpForViewFourGroups` (titles Move, Look, Change the issue (asks y/N), Other; no `[ / ]`, `w`, `n`, `R`).
4. `internal/ui/help_test.go` (or `timeline_test.go`): `TestTimelineKeyConsistency`, table test through `handleKey` via `press` on a fully wired view 4 model (hold, approve, open set; fixture with several Not-workable items, a failed issue and a queued one). Part A: every key the help names has an effect (state or cmd) in a state where it works. Part B: every key `a-z A-Z`, digits, `[ ] / = _ + - ? ,` and `enter esc tab shift+tab up down left right pgup pgdn` that has an effect on view 4 is listed via `helpListsKey(helpLines(4), k)`, except the aliases `=`, `_`, `ctrl+l`. Reuse `helpListsKey` and `effectKey`.
5. `TestTimelineFooterWidths`: widths 80, 120, 160, with and without hold/approve; width <= w, contains `? all keys`, at most 5 keys before it.
6. Goldens: `go test ./internal/ui -run 'Timeline|Help' -update` (no network); review diffs of `testdata/timeline-*.golden` (footer line only) and add `timeline-help-80x24.golden` / `timeline-help-120x40.golden` (new) mirroring the stages/md help goldens (`TestStagesHelpGolden`; model on `TestMasterDetailKeyConsistency` at help_test.go for step 4). Check that other goldens do not change.
7. `docs/proposal.md`, command-center bullets (the ones that say `?` shows help for specific views only and give each view's keys): update the view 4 description and the new footer; add view 4 to the list of views with their own help. Edit only those sentences.
8. Run `make fmt lint test`. PR description: the `h H t a o` selection clash, empty Filter/Run groups, nothing rebound.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/ui/...`). No network.
- `TestHelpForViewFourGroups` (help_test.go): titles as above; no `[ / ]`, `w`, `n`, `R`.
- `TestHelpOtherViewsUnchanged` (help_test.go): remaining shared views still equal `helpText`.
- `TestTimelineKeyConsistency` (help_test.go): every listed key works; every key with an effect is listed.
- `TestTimelineFooterWidths` (help_test.go): <= 80/120/160 cells, `? all keys`, 4-5 keys.
- Golden tests: timeline footer goldens and new timeline help goldens at 80x24 and 120x40.
- Edge cases: no Not-workable items (`enter` does nothing, footer still fits); no hold/approve wired; `a` on an issue with no queued plan; `t` on a non-failed issue (toast only); selection at either end of the list.

### Risk
Low. UI-only change in `internal/ui`, no protected paths, no public interfaces, no migrations, no security or concurrency impact. The one real hazard is merge conflicts with #770, #771 and #773-#777 in help.go, view.go and docs/proposal.md.

### Size
M. Files: internal/ui/help.go, view.go, timeline.go, help_test.go, testdata/timeline-*.golden and two new help goldens, docs/proposal.md.

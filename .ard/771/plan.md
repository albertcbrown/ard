# Plan for #771

## Implementation

### Steps
1. `internal/ui/help.go`: in `helpFor(view int)` (already a switch with `viewConfig`, `case 1` dashHelp, `case 2` stagesHelp on main) add `case 3: return masterDetailHelp()`; 4 and 5 keep `helpText`. Update the func's doc comment. New helper `masterDetailHelp() []helpSection` (new), same style as `dashHelp`/`stagesHelp`: an intro section (no title) then titled sections with two-space-indented rows. Only keys that work on view 3 today (inventory from `handleKey` in `keys.go`, `logKeyPress` in `logtab.go`, `hints` in `masterdetail.go`):
   - **Move**: `j/k  down/up` next/previous issue; `1-5` and `tab / shift+tab` switch view.
   - **Look**: `enter` open the issue page (needs a selection; esc comes back); `[ / ]` previous/next detail tab (Why, Plan, Jobs, Log, Labels); `o` open in the browser (needs a selection). Log tab rows: `v` raw/parsed, `up/down pgup/pgdn` scroll (pauses follow), `G/end` follow. Say plainly that on the Log tab up/down scroll the log and j/k still move the issue.
   - **Change the issue (asks y/N)**: `h`, `H`, `t`, `a` as in view 2's wording, each marked "needs a selection"; `a` "plans waiting for approval only"; `t` "failed issues only".
   - **Other**: `c` config, `p` pause/unpause, `+ / -` job slots, `r` or ctrl+l redraw, `q` quit (asks), `?` close help.
   - Do NOT add Filter or Run groups: nothing on view 3 filters, and `n` and `R` are view 2/1 only (`keys.go`: `m.view == 2 && key == "n"`, `key == "R" && m.view == 2`). Leave a `// #780 adds f/F and / (Filter) here` comment as dashHelp does. Add one "differs from view 2" row: left/right do nothing here (tabs use `[ ]`); `esc` does nothing on this page except close help; `enter` opens detail the same way; up/down move the issue except on the Log tab.
   Reason: issue asks exactly the working keys, grouped, in plain words.
2. `internal/ui/view.go` `footer()` view 3 block: replace the hard-coded string by a new `func (m Model) mdFooter() string` (in `masterdetail.go`) that builds parts like `stagesFooter`/`dashFooter` and is called from the `m.view == 3` branch of `footer()` in `view.go` (current text is the long `1-5 views  tab  ? help ...` string with `strings.Replace` edits): `j/k move`, `enter detail`, `[ ] tabs`, `o open` (only if `m.open != nil`), `a approve` (only if `m.approve != nil`), `h human  H hold` (only if `m.hold != nil`), `? all keys`; Log tab adds `v raw` before `? all keys` when `m.agentLog != nil`. Keep the toast, status and confirm overrides after it. Join with two spaces; cut so the result is at most 80 cells (drop `H hold`, then `h human`, then `a approve` first when too long; `Clean`/`Trunc` already wrap the result). Also keep the `strings.HasPrefix(footer, "1-5 views...")` view-2 check untouched.
3. `internal/ui/masterdetail.go` `hints()`: leave unchanged (inline detail-pane hint), unless a test shows it names a key not in the help.
4. `internal/ui/help_test.go`: change `TestHelpOtherViewsUnchanged` to loop over views 4 and 5 only (it currently lists 3, 4, 5; main's view 1 already left it); add `TestMasterDetailKeyConsistency` (table test): build a full model (agentLog, approve, hold, open, runNow set, view 3, a selected issue per group, Log tab for the log keys) and (a) press every key listed in `helpLines(3)` and require an effect (state change via an `effectKey`/`dashEffect`-style helper (model on `TestDashKeyConsistency`, `dashFullModel`, `selectIssue`) including `m.tab`, `m.selected`, `m.logRaw`, `m.logPaused`, or a non-nil cmd); (b) press every letter a–z, A–Z, digits, `[`, `]`, `+`, `-`, tab, enter, left, right, up, down, `pgup`, `pgdown`, `end`, `esc` and require that any key with an effect is listed (use `helpListsKey`, extend it for ranges like `1-5`, `[ / ]`). Mark each row of the table with "needs selection" where the effect needs one. Add `TestMDFooterWidths` (80 and 100 cols, all optional funcs set and none set; at most 80 cells; contains `? all keys`) and `TestMDHelpGolden` writing `testdata/md-help-80x24.golden` and `md-help-120x40.golden` using `helpAboveGlossary` (copy of `TestDashHelpGolden`).
5. Regenerate goldens with `cd internal/ui && go test -run 'MasterDetail|MDHelp|Golden|Frame' -update .` (no network). Expected diffs: view 3 footer rows in the default goldens (`80x24.golden`, `120x40.golden`, `200x60.golden`, `18x8.golden`, and the `-help` and `-approve` variants if view 3 is the default there) plus the new md-help goldens. Review `git diff internal/ui/testdata` so only footer and help rows change.
6. `docs/proposal.md`: in the command-center paragraph (the long Keys sentence containing "`?` shows help for view 2 only (Move, Look, ...") reword to say `?` shows page-specific help for views 2 and 3, list view 3's groups (Move, Look, Change the issue, Other) and give view 3's footer `j/k move  enter detail  [ ] tabs  o open  a approve  h human  H hold  ? all keys`. Also fix the Log tab text if it mentions the footer.

### Network inputs
None.

### Test plan
- `TestMasterDetailKeyConsistency` (`internal/ui/help_test.go`): every listed key has an effect on view 3; every key with an effect is listed. Edge: no selection (rows empty) so `o`, `enter`, `h`, `H`, `t`, `a` are inert but still listed as needing a selection; Log tab only keys tested on the Log tab and absent from the list otherwise (listed under the Log rows).
- `TestHelpForViewThree`: sections Move, Look, Change the issue, Other in order; no `n`, `R`, `w`, `left/right` key rows; no Filter or Run group.
- `TestMDFooterWidths`: footer at most 80 cells for every combination of `open/approve/hold/agentLog`, contains `? all keys`.
- `TestMDHelpGolden` and regenerated frame goldens in `internal/ui/testdata`.
- `TestHelpOtherViewsUnchanged`: views 4, 5 still the shared text; `TestHelpDrawsGlossary` still passes for view 3.
- Command: `make lint test` (or `go test ./internal/ui/...`). Failure case: a key handled but unlisted fails the test.

### Risk
Low. UI text and footer only in `internal/ui`; no protected paths, interfaces, migrations or concurrency. Merge conflicts are likely with #772 to #777 (#770 has landed), which edit `help.go` `helpFor`, `view.go` `footer()` and the same proposal.md paragraph; rebase before opening the PR. Real clash to raise in the PR: none found, but `esc` and `left/right` do nothing here while they work on view 2.

### Size
M (about 200 changed lines plus goldens). Files: `internal/ui/help.go`, `internal/ui/view.go`, `internal/ui/masterdetail.go`, `internal/ui/help_test.go`, `internal/ui/testdata/*.golden`, `docs/proposal.md`.

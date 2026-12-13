# Plan for #774

## Implementation

Refreshed against main at b4101f5 (siblings #770-#773, #775, #776 are merged: `helpFor`, `helpLinesFor`, `flattenHelp`, `jobPageHelp`, `scannerHelp` exist in `internal/ui/help.go`).

### Steps
1. `internal/ui/help.go`: add `const viewDetail = -2` (new, next to `viewJobPage`), a `detailHelp() []helpSection` (new, same style as `jobPageHelp`: intro section with empty Title, then titled sections), and a `case viewDetail: return detailHelp()` in `helpFor`. Rows are exactly the keys of the `if m.detail` switch in `handleKey` (`internal/ui/keys.go`, about line 135) plus the global keys handled before it:
   - Intro: "Issue page: one issue's facts, jobs and text. Keys act on this issue; changes ask y/N."
   - Move: `up/down` select a job; `pgup/pgdn  ctrl+u/ctrl+d` scroll the text; `j/k` next / previous blocked issue (say: not the next card as in view 2; inert when no issue is blocked).
   - Look: `enter` open the selected job's page (needs a job); `o` open the issue in the browser; `esc` back to the list.
   - Change the issue (asks y/N): `h` toggle ard:needs-human; `H` toggle ard:hold; `t` retry a failed issue (needs a failed issue). Unlike view 2 there is no `a`.
   - No Filter and no Run group: no key works for either here (the issue says list no key that does nothing). Say so in the PR.
   - Other: `c` config; `q` quit (asks y/N); `r  ctrl+l` redraw; `ctrl+c` stop now; `?  esc` close help. Closing line: "Every other key does nothing here, including 1-5, tab, a, n, p, +/-, R, w."
   - Check in code whether `r`/`ctrl+l` and `ctrl+c` are handled before the detail switch (read the top of `handleKey`); list only what is handled.
   - `h/H/t` do nothing when `m.hold == nil` (controls off); keep rows plain and note "(controls on)" only if the footer does the same.
2. `internal/ui/help.go` `helpLinesFor(m Model)`: add `if m.detail && !m.jobPage && !m.scPage && !m.cfgScreen { return helpLines(viewDetail) }` after the `scPage` branch. `renderHelp` (`internal/ui/view.go` about line 293) needs no change: it still appends the blocking-reasons glossary for every page except config and job page, so the detail help keeps the glossary (as `TestHelpDrawsGlossary` expects). Confirm the order: `jobPage` and `scPage` are checked before `detail` in `handleKey`, so they never show the detail help.
3. `internal/ui/view.go` `footer()` detail branch (about line 145): replace both long strings with 4-5 top keys plus `? all keys`, at most 80 cells. Without hold: `esc back  ↑/↓ job  enter job  j/k blocked  ? all keys` ; with `m.hold != nil`: `esc back  ↑/↓ job  enter job  h human  H hold  ? all keys`. Keep `confirmHold` and `confirmQuit` footers unchanged. Model on the job page footer.
4. `docs/proposal.md`: in the Command center keys text (Observability bullet) add one sentence for the issue detail page: `?` shows that page's keys only, grouped Move, Look, Change the issue, Other; j/k mean blocked issues there and `a` does nothing; update the footer wording. Do not edit other views' sentences (read the current text first; siblings already changed nearby lines).
5. Tests and goldens (below), then regenerate: `go test ./internal/ui -run 'Detail' -update` (flag in `internal/ui/ui_test.go`). Review the diffs of existing `testdata/detail-*.golden` files that include the footer, and the new `detail-help-*.golden`. No network.

### Network inputs
None.

### Test plan
Add to `internal/ui/help_test.go`, copying the shape of `TestJobPageHelpGroups`, `TestJobPageKeyConsistency`, `TestJobPageFooterWidth`, `TestJobPageHelpGolden`:
- `TestDetailHelpGroups`: `helpFor(viewDetail)` has titles Move, Look, Change the issue (asks y/N), Other; no Filter or Run title; rows do not list `a`, `n`, `R`, `w`, `1-5` as working keys.
- `TestDetailKeyConsistency` (table against `handleKey`): detail model with jobs, two blocked issues, an issue labelled `ard:executor:failed`, `hold` set and an `open` recorder. Listed keys (`up`, `down`, `pgup`, `pgdown`, `ctrl+u`, `ctrl+d`, `j`, `k`, `enter`, `o`, `esc`, `h`, `H`, `t`, `c`, `q`, `?`, plus `r`/`ctrl+l`/`ctrl+c` if handled) each change state, cmd or call. Then every other key (a-z, A-Z, 0-9, tab, shift+tab, `+`, `-`, `[`, `]`, `/`) must leave the model unchanged, so every handled key is listed and every listed key is handled. Derive the listed set from the help rows so the two cannot drift.
- `TestDetailFooterWidths`: widths 80, 120, 160, with and without hold: `ansi.StringWidth(footer) <= w`, contains `? all keys`; confirmHold and confirmQuit footers unchanged.
- `TestDetailHelpGolden`: 80x24 and 120x40, `detail = true`, `help = true`; `testdata/detail-help-80x24.golden`, `detail-help-120x40.golden`; `checkFrame` for exact frame size; glossary still below the help.
- Existing `TestHelpOtherViewsUnchanged`-style tests, `TestHelpDrawsGlossary`, `TestJobPageHelpGolden` and scanner help tests must still pass.
Command: `make lint test` (CLAUDE.md); `go test ./internal/ui` for the quick loop.
Edge cases: no jobs (enter inert), no blocked issues (j/k inert), `hold == nil` (h/H/t inert; footer and help must not claim them), tiny terminals (frame keeps exact size). Failure case: `t` on a non-failed issue toasts and opens no prompt.

### Risk
Low. Text and a one-line dispatch in `internal/ui`; no GitHub effects, no protected paths. Shared files `help.go`, `help_test.go`, `view.go` and `docs/proposal.md` can conflict with #791 (its plan touches `docs/proposal.md` and `internal/ui/stages.go`); keep edits additive.

### Size
M (about 150-250 changed lines excluding goldens). Files: `internal/ui/help.go`, `internal/ui/view.go`, `internal/ui/help_test.go`, `docs/proposal.md`, `internal/ui/testdata/detail-*.golden` (regenerated) and two new `detail-help-*.golden`.

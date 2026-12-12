# Plan for #774

## Implementation

### Steps
1. `internal/ui/help.go`: add `helpForDetail() []helpSection` (new) beside `helpFor`, in view 2's style (intro section with empty Title, then titled sections). Keep `helpFor(view int)` unchanged so sibling issues (770-777) that edit it do not conflict; add the detail branch in step 2. Inventory taken from the `if m.detail` switch in `handleKey` (`internal/ui/keys.go`) plus the global keys handled before it (`ctrl+c`, `r`/`ctrl+l`, the help toggle):
   - Move: `up/down` select a job (the issue's job list); `pgup/pgdn` (also `ctrl+u/ctrl+d`) scroll the description; `j/k` jump to the next / previous blocked issue (differs from view 2, where j/k move between cards: say so in the row).
   - Look: `enter` open the selected job's page (needs a job; no-op on an issue with no jobs); `o` open the issue in the browser; `esc` back to the previous view.
   - Change the issue (asks y/N): `h` toggle ard:needs-human, `H` toggle ard:hold, `t` retry a failed issue (toasts if not failed). No `a` here: approve is inert on this page, so it is NOT listed (differs from view 2; do not rebind).
   - Filter: no key works here. Per the issue ("no key that does nothing") omit the Filter group; same for Run (`n` is inert on the detail page) and `R`/`w`. Note this in the PR.
   - Other / Everywhere: `?` or `esc` close help; `c` config; `q` quit (asks); `r`/`ctrl+l` redraw; `ctrl+c` stop now. Do not list `1-5`, `tab`, `p`, `+/-`: they are inert on the page (`return m, nil // R, U, views and the rest are inert here`).
   - Mark "needs a selection": `enter` (needs a job), `h`/`H`/`t` need the controller's hold function (`m.hold != nil`) — say "(when controls are on)" only if the footer does the same; keep rows plain.
2. `internal/ui/help.go` / `internal/ui/view.go`: make `helpLines` take the page into account. Smallest change: in `renderHelp` (`view.go:322`) call `helpLinesFor(m)` (new) which returns `helpLinesOf(helpForDetail())` when `m.detail && !m.jobPage && !m.scPage`, else `helpLines(m.view)`. (jobpage.go:146 and scannerpage.go:225 also set `m.help`; those pages keep their current text since their own issues #775/#776 cover them. Check order so the job/scanner page never shows the detail help.) Refactor `helpLines` to share a flattening helper.
3. `internal/ui/view.go` `footer()` detail branch (`view.go:145-157`): replace both long strings with the top keys and `? all keys`, within 80 cells: `esc back  ↑/↓ job  enter job  j/k blocked  o open  ? all keys` (~58 cells) and, when `m.hold != nil`, `esc back  ↑/↓ job  enter job  h human  H hold  ? all keys` (drop `t`, `o`, `j/k` to fit; choose the final 4-5 keys in the PR and keep ≤80 cells). Keep the `confirmHold` and `confirmQuit` footers.
4. `docs/proposal.md`: in the Command center keys paragraph (the long "Keys:" text in the Observability bullet), add that `?` on the issue detail page shows help for that page only (groups Move, Look, Change the issue, Everywhere; lists only working keys; j/k mean blocked issues there, `a` does nothing) and update the footer text. Do not touch other views' sentences (siblings edit nearby text; expect merge conflicts).
5. Regenerate goldens: `go test ./internal/ui -run 'Help|Footer|Detail' -update` (flag `update` in `ui_test.go:21`); review the diff of `internal/ui/testdata/detail-*.golden` and any help golden for detail. Add new goldens `detail-help-80x24.golden` and `detail-help-120x40.golden` from a new test (below). No network.

### Network inputs
None.

### Test plan
Add to `internal/ui/help_test.go` (reuse `press`, `helpListsKey`, `checkFrame`, `helpAboveGlossary`, `update`):
- `TestDetailHelpGroups`: `helpForDetail()` has titles Move, Look, Change the issue (asks y/N), Everywhere; no Filter/Run group; no row mentions `a`, `n`, `R`, `w`, `1-5`.
- `TestDetailKeyConsistency` (table against `handleKey`): build a detail model with jobs, a blocked issue pair, an open issue with `ard:executor:failed` label and `WithHold`. For each listed key (`up`,`down`,`pgup`,`pgdn`,`ctrl+u`,`ctrl+d`,`j`,`k`,`enter`,`o`,`esc`,`h`,`H`,`t`,`c`,`q`,`?`) assert the model state, cmd or open call changes. Then for every key string (a-z, A-Z, digits, tab, shift+tab, `+`, `-`, `[`, `]`, `/`, `=` ) assert: if it has an effect and is not listed, fail (every handled key is listed). Expect `a`, `n`, `R`, `p`, `w`, `1-5` to have no effect.
- `TestDetailFooterWidths`: widths 80, 120, 160, with and without `hold`: `ansi.StringWidth(footer) <= w`, contains `? all keys`; confirm/quit footers unchanged.
- `TestDetailHelpGolden`: 80x24 and 120x40, `m.detail = true`, `m.help = true`; files `testdata/detail-help-<w>x<h>.golden`; `checkFrame` for exact frame size.
- `TestJobAndScannerPageHelpUnchanged`: `m.jobPage` / `m.scPage` help equals `helpLines(m.view)`.
- Existing `TestHelpOtherViewsUnchanged`, `TestHelpDrawsGlossary` (glossary still drawn under the detail help) must pass.
Command: `make lint test` (CLAUDE.md); `go test ./internal/ui` for the quick loop.
Edge cases: no jobs (enter inert), no blocked issues (j/k inert), `m.hold == nil` (h/H/t inert, so footer and help must not claim them: build the hold rows only when `m.hold != nil` or word as "(when controls are on)"), 18x8 and tiny terminals (frame still exact size).

### Risk
Low. UI text only, no GitHub effects, no protected paths (internal/ui, docs/). Interface risk: `helpFor`/`helpSection` are shared with sibling issues #770-#777; adding a separate `helpForDetail` and a one-line dispatch in `renderHelp` minimises conflicts, but `help.go`, `help_test.go`, `view.go` and `docs/proposal.md` will conflict if siblings merge concurrently.

### Size
M (about 150-250 changed lines excluding goldens). Files: `internal/ui/help.go`, `internal/ui/view.go`, `internal/ui/help_test.go`, `docs/proposal.md`, `internal/ui/testdata/detail-*.golden` (regenerated plus two new `detail-help-*.golden`).

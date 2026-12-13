# Plan for #776

## Implementation

### Steps
1. `internal/ui/help.go`: add `scannerHelp() []helpSection` (new), in view 2's style (untitled intro section, two-space-indented rows). Do not change `helpFor(view)`; siblings #770-#777 edit it. Inventory from `scannerKey` (`internal/ui/scannerpage.go`) plus the keys `handleKey` (`internal/ui/keys.go`) handles before it: `ctrl+c`, `r`/`ctrl+l`, then the confirm and help handlers. Nothing else works here: `1-5`, `tab`, `c`, `p`, `+`/`-`, `o`, `n`, `h`, `H`, `a`, `t` all fall into `scannerKey` and do nothing. Sections:
   - intro: "Scanner page: the runs of one scanner and the issues it filed. Nothing here changes GitHub."
   - Move: `j/k` or up/down: previous/next run (run list only); `pgup/pgdn` (also `ctrl+u/ctrl+d`): scroll the log (log only).
   - Look: `enter`: read the selected run's log, read-only (needs a run; a running run follows its live tail, a finished run shows the redacted copy only); `esc`: close the log, or leave the page (comes back to the Next tick box).
   - Change the issue / Filter / Run: omit these groups (no key does anything there) and say so in the PR. Do not list `n`.
   - Other: `r`/`ctrl+l` redraw; `q` quit (asks); `ctrl+c` stop now; `?`/`esc` close help.
2. `internal/ui/help.go`: refactor `helpLines(view int)` to share a flatten helper `flattenHelp([]helpSection) []string` (new) and add `helpLinesFor(m Model) []string` (new) returning `flattenHelp(scannerHelp())` when `m.scPage`, else `helpLines(m.view)`. If #774 has landed its own `helpLinesFor`, add the `m.scPage` case to it instead (check `m.scPage` before `m.detail`).
3. `internal/ui/view.go`: `renderHelp` (line ~300, `text0 := helpLines(m.view)`) calls `helpLinesFor(m)` instead; keep the cfgScreen branch and the Blocking reasons append. Footer (`footer()`, scPage block, about line 125): run list `"esc back  ↑/↓ run  enter log  ? all keys  q quit"`; log `"esc back  pgup/pgdn scroll  ? all keys  q quit"`. Both are under 80 cells; keep the `quit? y/n` override.
4. `internal/ui/scannerpage.go`: the page header hint already matches; no key change. Do not rebind anything.
5. `internal/ui/help_test.go` (or `scannerpage_test.go`): tests in Test plan. Regenerate goldens with `go test ./internal/ui -run 'Scanner|Help' -update` and review the diff.
6. `docs/proposal.md`, the "Command center, scanner page" paragraph (line ~577): replace "`n` still runs the scanner now" (the code does not handle `n` there) with the real keys and say `?` shows help for this page only; and in the long command-center paragraph add the scanner page to the page-specific help sentence and its footer. Edit only these sentences to ease merges with the siblings.

### Network inputs
None.

### Test plan
Command: `go test ./internal/ui` (then `make lint test`). No network.
- `TestScannerHelpGroups`: `scannerHelp()` titles are Move, Look, Other; no row mentions `n`, `a`, `h`, `H`, `t`, `1-5`, `[ / ]`, `w`, `R`.
- `TestScannerKeyConsistency` (table test through `handleKey` via `press` on a model with `scPage`, `scanners` set, two runs loaded, `scLoaded`): part A, each listed key has an effect in the state where it works (`j/k/up/down`, `enter` and `esc` on the run list; `pgup/pgdn/ctrl+u/ctrl+d` in a log longer than the screen; `esc` in the log; `?`, `q`, `r`, `ctrl+l`; `ctrl+c` returns a cmd). Part B, every key `a-z A-Z`, digits, `tab`, `shift+tab`, `+ - = _ [ ] /`, `enter esc up down left right pgup pgdown ctrl+d ctrl+u` with an effect in either state (run list or log) must be listed (`helpListsKey` on `helpLines` of the page). Effect = change in an `effectKey`-style tuple (add `scSel`, `scLog`, `scScroll`, `scPage`, `confirmQuit`, `help`) or non-nil cmd.
- `enter` with no runs has no effect (needs a selection).
- `TestScannerFooterWidths`: footer in both states at most 80 cells, contains `? all keys`; `quit? y/n` while confirming.
- `TestScannerHelpGolden`: `testdata/scanner-help-80x24.golden` and `scanner-help-120x40.golden` via `helpAboveGlossary`; other `*-help` goldens unchanged except where they show a scanner footer.
- Regression: `TestHelpOtherViewsUnchanged` still passes; opening help from the scanner page then `esc` returns to the page.
- Update `scanner-page-*.golden` and `scanner-log-*.golden` if they include the footer.

### Risk
Low. UI text only in `internal/ui` and `docs/proposal.md`; no protected paths, public interfaces, migrations, security or concurrency changes. Conflict risk is high: #770-#775, #777 edit `help.go`, `help_test.go`, `view.go` and `docs/proposal.md`; #775 also edits `keys.go` and the job page, which shares `renderHelp`. Rebase before the PR.

### Size
M (about 150-250 changed lines excluding goldens). Files: `internal/ui/help.go`, `internal/ui/view.go`, `internal/ui/help_test.go` (or `scannerpage_test.go`), `internal/ui/testdata/*.golden`, `docs/proposal.md`.

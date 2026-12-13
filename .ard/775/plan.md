# Plan for #775

## Implementation

### Steps
Key inventory of the job page today (`handleKey` in `internal/ui/keys.go` sends to `jobKey` in `internal/ui/jobpage.go` after the global keys): `ctrl+c` (stop now), `r`/`ctrl+l` (redraw; handled before `jobKey`), `?` (help), `q` (asks y/N, then `y`/`enter` quits), `esc` (from the file view back to the file list, else back to the issue detail with the same job selected), `down`/`j` and `up`/`k` (select a file; list only, inert in the file view), `enter` (open the selected file read-only; needs a selected file; inert in the file view), `pgdown`/`ctrl+d` and `pgup`/`ctrl+u` (scroll; file view only). NOT handled on the job page: `1`-`5`, `tab`, `c`, `p`, `+`/`-`, `o`, `h`, `H`, `a`, `t`, `n`, `w`, `R`, `[`/`]` (`jobKey` swallows them). So Change the issue, Filter and Run have no keys here: omit those groups and say so in the PR (the issue lists the group names generically; "no key that does nothing" wins). `j/k` and `enter` differ from view 2 (`enter` there opens the issue page; here it views a file; `j/k` pick a file, not a card): say so in the rows. `ctrl+d`/`ctrl+u` are undocumented today.

1. `internal/ui/help.go`: add `jobPageHelp()` (new) returning `[]helpSection`, and add a `viewJobPage` constant (new, like `viewConfig`, value -1) so `helpFor(viewJobPage)` returns it and `helpLines(viewJobPage)` works for tests. Keep `helpFor(view int)` and `helpLines(view)` signatures unchanged (sibling issues #770-#774, #776, #777 edit the same switch; merge into theirs if landed). Sections: intro ("Job page: one job's facts and its committed output files. Read-only; nothing here changes GitHub."), Move (`up/down  j/k` select a file in the list, `pgup/pgdn  ctrl+u/ctrl+d` scroll a file you are viewing), Look (`enter` view the selected file read-only, needs a file in the list; unlike view 2 it does not open the issue; `esc` back: from a file to the list, from the list to the issue detail), Other (`r  ctrl+l` redraw, `q` quit asks y/N, `ctrl+c` stop now, `?  esc` close help). Mark "needs a selection" on `enter`.
2. `internal/ui/view.go` `renderHelp` (~line 300): where it does `text0 := helpLines(m.view)` and handles `m.cfgScreen`, add a `m.jobPage` case using `helpLines(viewJobPage)` and, like the config page, skip the "Blocking reasons" glossary (it is about issue cards, not this page).
3. `internal/ui/view.go` `footer()` job-page branch (lines ~135-144; it currently ends `? help  q quit`): list view `esc back  ↑/↓ file  enter view  ? all keys  q quit`; file view `esc back  pgup/pgdn scroll  ? all keys  q quit`. Both at most 80 cells (about 50); the confirmQuit override stays. Also change the hint in `renderJobPage` only if golden width needs it (leave otherwise).
4. `internal/ui/help_test.go` (and `jobpage_test.go` helpers): add tests below.
5. Regenerate goldens with `go test ./internal/ui -run 'Job|Help' -update` (flag `update` in `internal/ui/ui_test.go`; no network). Affected: `testdata/job-page-*.golden`, `job-file-*`, `job-nolog-*`, plus a new job help golden at 80x24 (new). Review the diff by eye.
6. `docs/proposal.md` line ~576 "Command center, job page": add the key list (`up/down`/`j/k`, `enter`, `pgup/pgdn`/`ctrl+u/ctrl+d`, `esc`, `r`, `q`, `?`), the footer text and that `?` shows page-specific help. Also adjust the sentence on `?` help for other views if siblings changed it; merge by hand.

### Network inputs
None.

### Test plan
In `internal/ui/help_test.go`, using the job page model helpers in `jobpage_test.go`:
- `TestJobPageHelpGroups`: `helpLines(viewJobPage)` has titles Move, Look, Other; no Change/Filter/Run groups; no row names `a h H t n o w R c p [ ] 1-5 tab +/-`.
- `TestJobPageKeyConsistency` (table over a key list against `handleKey`): with a loaded job and two files, every key the help lists (`up down j k enter esc pgup pgdn ctrl+u ctrl+d q ? r ctrl+l`) changes state or returns a cmd in the state where it is meant to work (list vs file view; `enter` needs a file, and with no files is inert); every key in a-zA-Z, 0-9, `tab`, `shift+tab`, `+ - = _`, arrows, `enter`, `esc`, pgup/pgdn, ctrl+d/u that has an effect on the page is in the help (`helpListsKey`), and keys outside the list (`a h H t n o w R c p 1-5 tab [ ]`) have no effect.
- `TestJobPageFooterWidth`: list and file footers are at most 80 cells, contain `? all keys`; confirmQuit still shows `quit? y/n`.
- Existing `TestHelpOtherViewsUnchanged` keeps passing (non-job-page help untouched).
- Goldens: job help at 80x24 and 120x40; footer changes in existing job goldens.
- Edge: no files, load error, `jobs == nil`: `?` still opens the job help.
- Run `go test ./internal/ui/...` then `make lint test`.

### Risk
Low. UI text and footer only; no protected paths from `.ard/config.yaml`, no interface, migration, security or concurrency change (the page still reads only redacted committed copies). Main risk is merge conflicts with sibling help issues in `help.go`, `help_test.go`, `view.go`, goldens and `docs/proposal.md`.

### Size
M (about 150-250 changed lines plus goldens). Files: `internal/ui/help.go`, `internal/ui/view.go`, `internal/ui/help_test.go`, `internal/ui/testdata/*.golden`, `docs/proposal.md`.

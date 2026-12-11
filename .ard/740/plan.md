# Plan for #740

## Implementation

### Steps
1. `internal/ui/model.go` (`viewNames`, ~line 184): change `"Pods"` to `"Issues"`. Reason: the header at `internal/ui/view.go:125` reads this array, so it becomes `[2 Issues]` at every size. Do not touch tab order.
2. `internal/ui/view.go` (`helpText`, ~line 342): add a line right after `"  1-5  tab/shift+tab   switch to view 1-5 / next or previous view"`, for example `"                    1 Dashboard  2 Issues  3 Master-detail  4 Timeline  5 Calm"`. Build the line from `viewNames` if that is simple, otherwise a literal. Keep every help row within the narrowest golden (`fit` truncates, so check the 18x8 and 80x24 output stays sensible).
3. `internal/ui/stages.go` (~lines 16 and 377): update the comments "view 2" to "view 2 (Issues)". Identifiers, `stages_test.go` and golden file names stay as they are.
4. `internal/ui/ui_test.go` (near line 230): add a table test `TestHeaderViewNames` with cases 1 to 5 whose expected labels are written as literals (`[1 Dashboard]`, `[2 Issues]`, `[3 Master-detail]`, `[4 Timeline]`, `[5 Calm]`) at sizes 80x24, 120x40 and 160x45. Add a help test that sets `m.help = true` and asserts the stripped render contains `2 Issues` (at 120x40).
5. `docs/proposal.md`: add a bullet "**Command center, view 2 (Issues).**" directly after the view-1 bullet (line 566), before the scanner-page bullet. It describes six stage columns (Intake · triage, Waiting on you, Work, Review, Merge · CI, Done · today), `←`/`→` for stage and `j`/`k` for card, the 140 and 100 column breakpoints, the narrow stage strip, and the PR-hold and queued-slot cards. Say "the Dashboard's Issues box" when meaning view 1. Also change nothing in the long line 570 except, if wanted, nothing at all.
6. Regenerate goldens: `go test ./internal/ui -update`. Review `git diff internal/ui/testdata`: only line 1 of the six `stages-*` goldens (Pods to Issues) and the help goldens (`80x24-help`, `120x40-help`, `200x60-help`, `18x8-help`, new names line) should change. Any other golden changing is a bug.
7. Run `make lint test`.

### Network inputs
None.

### Test plan
- `TestHeaderViewNames` (`internal/ui/ui_test.go`): views 1-5 at three sizes, expect the literal labels above, in particular `[2 Issues]`.
- Help render test (`internal/ui/ui_test.go`): `m.help = true`, expect `2 Issues` in the output.
- Existing golden tests (`stages_test.go`, the `-help` mode at ui_test.go:89) after regeneration.
- Edge cases: 18x8 help (very narrow, rows are cut with an ellipsis, so the test checks 120x40 only); the existing loop at ui_test.go:232 still passes.
- Command: `make lint test`.

### Risk
Low. A label and help text change in `internal/ui`, plus a docs bullet. No protected paths, interfaces, migrations or concurrency. The owner's two open choices (the Dashboard box title, the PR-hold and queued cards) follow the issue's defaults: keep both.

### Size
S. Files: `internal/ui/model.go`, `internal/ui/view.go`, `internal/ui/stages.go`, `internal/ui/ui_test.go`, `docs/proposal.md`, the six `internal/ui/testdata/stages-*.golden` and four `*-help.golden` files.

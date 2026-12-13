# Plan for #773

## Implementation

### Steps
Key inventory of view 5 today (`handleKey` in `internal/ui/keys.go`, `selectedIssue`/`move` there, `calm.go`): `1`-`5`, `tab`, `shift+tab`; `j`/`down`, `k`/`up` (move the Do next selection, `move` clamps `calmSel`); `enter` (expand/collapse the card, `calmOpen`); `esc` (collapse); `h`, `H`, `t`, `a`, `o` (act on `selectedIssue()`, need a Do next item; `a` only works when an approval is queued for it and an approve handler exists; `t` only on a failed issue); `p`; `+`/`=`, `-`/`_`; `c`; `?`; `q`; `r`/`ctrl+l`; `ctrl+c`. Not handled on view 5: `[` `]` (view 3 only), `n` (views 1, 2), `R` and `w` (view 2). `enter` means "expand" here, not "open the issue page" as in view 2; say so in the row. `j/k` move through Do next only.

1. `internal/ui/help.go`: refactor `helpFor(view)` so view 5 returns its own sections. Add a new `calmHelp()` (new) returning `[]helpSection`: intro row ("Calm (view 5): what needs you, then what is running. Keys act on the selected Do next item. Anything that changes GitHub asks first."), then Move (`j/k`/arrows select the Do next item; `1-5`, `tab`/`shift+tab` switch view), Look (`enter` expand or collapse the card, not open the page as in view 2; `esc` collapse; `o` open in browser; needs a selection), Change the issue (asks y/N; need a selection: `h`, `H`, `a` (only for plans waiting for approval), `t` (failed issues only)), Filter (one row: "none on this page", or omit the group if the owner prefers "no key that does nothing"; recommended: omit it and say so in the PR since the issue lists Filter generically), Run (`+`/`-` job slots, `p` pause/unpause; `n` is not listed since it does nothing here), Other (`c` config, `r`/`ctrl+l` redraw, `q` quit asks, `ctrl+c` stop now, `?`/`esc` close help). Keep `helpFor`'s existing view-2 branch and the default branch intact; if #770/#771/#772 have landed by then, merge into their switch rather than replacing it.
2. `internal/ui/view.go` `footer()`: add `if m.view == 5` branch (new helper `calmFooter()`) producing e.g. `j/k select  enter expand  o open  a approve  h human  ? all keys` (fits 80 cells; pick the top 4-5 keys, show h/H/t/a only when `m.hold != nil` as the default footer does). It must be set before the toast/status/confirm overrides so those still win. Reuse `Clean` and the width rules `stagesFooter` uses.
3. `internal/ui/help_test.go`: add tests (below).
4. Regenerate goldens that change: calm-*.golden footers and the `*-help.golden` for view 5 if any (see how `TestStagesHelpGolden` and the calm golden tests regenerate: the repository's update flag in `internal/ui/ui_test.go`/`calm_test.go`; run it offline). Review the diff by eye.
5. `docs/proposal.md`: in the Command center paragraph, update the sentence beginning "`?` shows help for view 2 only (...)" to also say view 5 (Calm) has its own help (Move, Look, Change the issue, Run, Other) and give the new view 5 footer. If sibling issues edited the same sentence, merge by hand. Mention that `enter` on view 5 expands the card.

### Network inputs
None.

### Test plan
In `internal/ui/help_test.go`, using the `press`/model helpers there (`stagesFullModel` is the pattern; add a calm model with Do next items, a queued approval and a failed issue):
- `TestCalmHelpGroups`: `helpFor(5)` titles are Move, Look, Change the issue (asks y/N), Run, Other; no row mentions `n` wake, `R`, `w`, `[ ]`.
- `TestCalmKeyConsistency` (table test against `handleKey`): every key listed in `helpLines(5)` has an effect (`effectKey`-style comparison of model state or cmd) with a selection; every key from `a-zA-Z`, digits, `tab`, `esc`, `enter`, `+ - = _`, `ctrl+l`, arrows that has an effect on view 5 is listed. Selection-needing keys: with no Do next item, `h/H/t/a/o/enter` have no effect, and help marks them "needs a selection".
- `TestCalmFooterWidths`: at widths 80, 120, 160 the footer is at most the width and contains `? all keys`; with `m.hold == nil` the h/H/t/a keys are absent.
- Footer overrides: toast, status and confirm prompts still replace the calm footer.
- Existing `TestHelpOtherViewsUnchanged` must be updated to exclude view 5.
- Goldens: calm-idle/busy at 80x24, 120x40, 160x45 and a new calm help golden at 80x24.
- Run `go test ./internal/ui/...` then `make lint test`. No network.

### Risk
Low. UI-only text and footer change; no protected paths from `.ard/config.yaml`, no interface changes, no concurrency or security code. Main risk is merge conflicts with sibling help issues (#770-#772, #774-#777, #780) in `help.go`, `help_test.go`, `view.go`, goldens and `docs/proposal.md`.

### Size
M (about 150-250 changed lines, plus golden files). Files: `internal/ui/help.go`, `internal/ui/view.go`, `internal/ui/help_test.go`, `internal/ui/testdata/*.golden` (calm and help goldens), `docs/proposal.md`.

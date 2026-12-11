# Plan for #743

## Implementation

Scope decision: this plan does view 2 (Issues) in full and builds `helpFor` so other views can adopt page help later. Views 1, 3, 4, 5, the detail page and the job page keep today's text in this PR (the lead allowed the split; the owner's widened scope becomes follow-up issues, one per view). `f`/`F`, `/` and `R` do not exist yet (#744, #745 not landed), so their rows are not added here.

### Steps

1. `internal/ui/help.go` (new): `type helpSection struct{ Title string; Rows []string }` and `func helpFor(view int) []helpSection`. View 2 returns the groups Move, Look, Change the issue, Choose what you see (only `n` now; `f`/`F`, `/`, `R` are added by #744/#745) and Everywhere, with the draft text from the issue. Every other view returns the current `helpText` lines as one untitled section, so their output is byte-identical. Move the `helpText` var from `view.go:335` here and keep it as the fallback. Reason: one source of truth for the key-consistency test.
2. `internal/ui/view.go` `renderHelp` (line ~369): build `text0` from `helpFor(m.view)` instead of `helpText`; keep the glossary and borders. Reason: page-specific help.
3. `internal/ui/stages.go` `stageKey`:
   - `o`: use the PR URL when the card has `PR > 0` and no issue (add a `cardPR()` helper beside `cardIssue`; build the URL like `IssueURL` with `/pull/N`, new `PRURL(repo, n)` in `keys.go`). Toast `opened #N in the browser`; on error `could not open the browser: <err>` (use `m.setToast`). Apply the same error toast to the shared `o` in `keys.go:~219`.
   - `a`: when the card has an issue but it is not in `snap.Queue`, `m.setToast("#N has no plan waiting for approval")`.
   - `n`: map the stage to a loop (`stIntake`→`triage`, `stWork`→`workers`, `stReview`→`reviewers`, `stMerge`→`merger`) and return the `m.runNowCmd("loop", name)`; `stageKey` must change to return `(tea.Cmd, bool)` or handle `n` in `handleKey` before the `stageKey` call (`keys.go:149`). Stages `stYou` and `stDone`: toast `no loop for this column`. Guard on `m.runNow == nil`. Toast `woke <loop>` on success (check `runNowDoneMsg` handling in `model.go`).
4. `internal/ui/stages.go:109` set the Waiting column hint to `a approve · enter open`; line 423 change the narrow hint to `←/→ switch stage`.
5. `internal/ui/view.go` footer (the `m.view == 2` block ~line 233): replace with `←/→ stage  j/k move  enter open  h human  H hold  a approve  ? all keys` (hold and approve parts only when `m.hold`/`m.approve` set; `enter: nothing to open` when `cardIssue()==0`). Drop `h`/`H` last at 80 columns; keep it at most 80 cells (leave a clearly marked slot where #744 adds `f filter  / search`).
6. `internal/ui/view.go` `holdPromptLine`: use the wording from the issue for the four cases (`#N needs a person? ...`, `Clear needs-human on #N (and its open ard PR)? ...`, `Hold #N? ...`, `Release hold on #N? [y/N]`). Update the toasts in `model.go:~229-236` and the `holdDoneMsg` handling for `#N marked: needs a person`, `#N cleared: ard can work on it again`, `released #N` (check existing text first). Keep prompts the same in the detail view, which shares this function.
7. `internal/ui/view.go` `Render` default case: for view 2 draw `renderStages` even while `confirmHold` is set, and overwrite `body[0]` with `holdPromptLine` (as run-now does at ~line 306). For `confirmApprove` keep the fallback approval panel, as the issue says "keep today's approval panel"; toast on approve success: `approved #N; <role> starts on the next workers tick`. Views other than 2 keep the fallback behaviour.
8. Update goldens with `go test ./internal/ui -update` and review the diff: `stages-*` and `hold-*` change; add new `stages-help-80x24` and `stages-help-120x40` goldens.
9. `docs/proposal.md`: extend the view-2 (Issues) bullet with the key map and prompt wording, and rewrite the `h`/`H` description near line 569 to the new prompt words (locate it with grep; line numbers drift).

### Network inputs

None.

### Test plan

Command: `make lint test` (`go test ./internal/ui` for the quick loop).
- `TestHelpForViewTwoGroups` (`internal/ui/help_test.go`, new): `helpFor(2)` has Move, Look, Change the issue, Choose what you see, Everywhere; no row containing `[ / ]`.
- `TestHelpOtherViewsUnchanged`: `helpFor(3)` rows equal the old `helpText`; existing help goldens stay unchanged.
- `TestStagesKeyConsistency`: for each key named in `helpFor(2)`, send it on view 2 with the busy snapshot and assert a model change, a prompt or a toast; then send every `a`-`z`, `A`-`Z` key and assert any key with an effect appears in the help (exempt global keys listed in Everywhere).
- `TestStagesFooterWidths`: view 2 footer at 80, 120, 160 columns fits the width and holds `? all keys`; `enter: nothing to open` on a card without an issue.
- `TestStagesHoldPromptKeepsBoard`: `h` and `H` leave the stage board drawn with the prompt on body line 1 (stages_test.go).
- `TestStagesNWakesLoop`: Work card, `n` calls the fake runNow with `("loop","workers")`; Done column gives toast `no loop for this column`; `runNow == nil` does nothing.
- `TestStagesOpenPR`: PR card `o` opens the PR URL; issue card the issue URL; open error gives `could not open the browser: ...`.
- `TestStagesApproveNoPlan`: `a` on a card not in the queue sets the toast.
- Edge: empty board, narrow layout hint without `h/l`, dry-run toasts (`dry-run: would ...`).

### Risk

Low to medium. UI-only in `internal/ui`; no protected paths, migrations or concurrency beyond the existing `runNow` command. Many goldens change, so review diffs carefully. The shared `holdPromptLine` also feeds the detail page.

### Size

L. Files: `internal/ui/help.go` (new), `help_test.go` (new), `view.go`, `keys.go`, `stages.go`, `model.go`, `stages_test.go`, `hold_test.go`, `testdata/*.golden`, `docs/proposal.md`.

# Plan for #720

## Implementation

### Steps
1. `internal/ui/model.go`: generalise the injected function from `hold func(n int, release bool)` to `hold func(n int, label string, release bool) (string, error)` (update `WithHold`, the field at line 25). Add `Label string` to `holdPrompt` and `label string` to `holdDoneMsg`. Delete `holdKeyFor`. Reuses #712's wiring instead of a parallel function.
2. `internal/ui/keys.go`: `holdKey(n int)` becomes `holdKey(n int, label string)`; it sets release when `findOpen(m.snap, n).Labels` contains `label`. In `handleKey`: the `y` branch passes `it.Label`; the list-view `case "h"` calls `m.holdKey(sel, labels.NeedsHuman)` and a new `case "H"` calls `m.holdKey(sel, labels.Hold)`; the drill-in switch (`m.detail`) splits `case "h", "H"` into `h` (needs-human) and `H` (hold) on `m.detailIssue`. Any non-`y` key still cancels.
3. `internal/ui/stages.go` `stageKey`: remove the `"h"` and `"l"` stage moves (keep `left`/`right`); `case "h"` now calls `holdKey(cardIssue(), labels.NeedsHuman)` and returns true; `case "H"` calls it with `labels.Hold`. `l` becomes inert.
4. `internal/ui/model.go` `holdDoneMsg` handler: on success for `labels.Hold` with `!release`, when `m.snap.Running` has a job with `Issue == n` and a worker stage (check the stage constant used in `internal/snapshot`), set the toast to `held #N; the running worker job finishes first`. Under dry-run the servecmd line is `dry-run: ...`; keep it unchanged (skip the suffix when the line starts with `dry-run`). Failure toast uses the label-appropriate verb as today.
5. `internal/ui/view.go`: `holdPromptLine` by label. Needs-human texts stay as they are. Hold: `Hold #N (add ard:hold; ard stops working on it)? [y/N]`; release: `Release hold on #N (remove ard:hold)? [y/N]`. Footers (`footer()`, lines ~145-182): replace `holdKeyFor(m.view)` use with a fixed `h needs-human  H hold` in every view and the drill-in; view 2 footer changes `h/l stage` to `←/→ stage`. Help text (line ~272): replace the `h` line with `h  needs-human: toggle ard:needs-human (asks y/N)` and add `H  hold: toggle ard:hold (asks y/N)`; update the view-2 key lines to say arrows only.
6. `internal/servecmd/hold.go`: change `holdFn` to return `func(n int, label string, release bool) (string, error)`. For `labels.NeedsHuman` keep the existing body (issue + open PR, wake). For `labels.Hold`: `fx.AddLabels(ctx, n, labels.Hold)` or `fx.RemoveLabel(ctx, n, labels.Hold)` on the issue only, never listing PRs; lines `held #N` / `released hold on #N`, with `dry-run: would hold #N` / `dry-run: would release hold on #N` under `fx.DryRun()`; wake `"ui-hold"` for `triage` on a real release. Any other label returns an error. Update `serve.go:432` and `ui.go:29` signatures (no wiring change otherwise).
7. Tests, see Test plan. Update `internal/ui/hold_test.go`, `internal/ui/stages_test.go` (view-2 `h`/`l`/`H` cases) and `internal/servecmd/hold_test.go` for the new signature.
8. Goldens in `internal/ui/testdata`: regenerate with the repo's update flag (find it in `internal/ui/ui_test.go`; usually `go test ./internal/ui -update`) and review the diff: help frames, view-2 footer frames, and new prompt frames for hold and release.
9. `docs/proposal.md` line ~568 (Command center keys): `h` toggles `ard:needs-human` in every view (drop the "`H` in view 2" clause); add `H` toggles `ard:hold` on the issue only after a y/N prompt, a running job finishes first, other labels stay; view 2 moves between stages with the arrow keys only. Check `docs/site/` for a key list and update it too.

Out of scope: the issue detail page (#718) has not landed; the drill-in and list views are covered, the detail page follows in whichever change lands second.

### Network inputs
None.

### Test plan
Command: `make lint test` (focused: `go test ./internal/ui ./internal/servecmd`). `TestNoGitHubImport` must still pass (ui imports only `internal/labels`, already imported).
- `internal/ui/hold_test.go`: `H` with no `ard:hold` opens the hold prompt; with it opens the release prompt; `y` calls the fake with (n, `ard:hold`, release); `n`, `esc` and other keys cancel with no call; `H` works in views 1-5 and in the drill-in; `h` still opens the needs-human prompt in each view including view 2; `H` on a needs-human-only issue still opens the hold prompt (labels are independent); no selection or nil fn does nothing; running worker job gives the "finishes first" toast, none gives plain `held #N`; error shows a failure toast.
- `internal/ui/stages_test.go`: in view 2 `h` and `l` no longer move the stage (`h` opens a prompt, `l` is inert); `left`/`right` still move.
- Goldens: hold prompt, release prompt, help, view-2 footer.
- `internal/servecmd/hold_test.go` (GitHub fake): hold adds only `ard:hold` to the issue and no PR gets a label; release removes only `ard:hold` and leaves `ard:needs-human`, `ard:executor:failed`, `ard:tests:failed`; dry-run makes no change and says so; add error propagates; unknown label errors; existing needs-human tests pass with the new signature.

### Risk
Low. UI and servecmd only, no protected paths from `merge.protected_paths` and no migrations. The change moves shipped keys (view 2 `h`/`l`/`H`) so help, footer and tests must change together. Labels change only through the effect layer.

### Size
M. Files: `internal/ui/{model,keys,stages,view}.go`, `internal/ui/{hold,stages}_test.go`, `internal/ui/testdata/*.golden`, `internal/servecmd/{hold,hold_test,serve,ui}.go`, `docs/proposal.md`.

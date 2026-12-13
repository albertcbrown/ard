# Plan for #871

## Implementation

### Steps
1. `internal/ui/help.go` (reason: help text is all literals). Keep the existing literals as the default text. Add a Model-aware path: change `helpFor(view int)` to `func (m Model) helpFor(view int) []helpSection` (or add `helpForModel`) and keep package-level `helpFor(view)`/`helpLines(view)` as wrappers that use `Model{}` (the default map), so every existing `help_test.go` call and golden stays valid. Rebuild each section function (`dashHelp`, `stagesHelp`, `masterDetailHelp`, `timelineHelp`, `calmHelp`, `issueListHelp`, `jobPageHelp`, `detailHelp`, `scannerHelp`, `configHelp`, `helpText`) as methods taking the screen (`keymap.Screen*`) and building each row from `m.keyLabel(screen, name)` (new helper `m.keyList(screen, name)` joining all effective keys with `/` for rows like "j/k  down/up"). Keep column padding by formatting the key column with a fixed width (`%-14s` / `%-18s` as the existing rows use) so default output is byte-identical. Rows for actions with no remappable key (esc, ctrl+c, ?, y/N text, "1-6") stay literal; "1-6" becomes the six `view_*` keys only when any differs from default.
2. `internal/ui/help.go`, `helpLinesFor(m Model)` and `internal/ui/view.go:310-314`: call the Model-aware help builders so the help overlay and the config/job-page branches use `m`'s map. `internal/ui/config_test.go:204` and `scannerhelp_test.go` keep working via wrappers.
3. Footers still holding literals, switch to `m.keyLabel`, keeping the default string identical (compare against the default map as `pageHint` in `internal/ui/jobpage.go` does, or build from labels; the default must render the same text):
   - `internal/ui/view.go`: `defaultFooter` (as a method `m.defaultFooter()`) and the `strings.Replace`/`HasPrefix` hacks that depend on its text (lines ~124, 191), the issue-detail footer (~148-150), `"unpause? y/enter"`, `"quit? y/n"`, `"y confirm  any other key cancels"`, `"y run now ..."` and the approve prompt (`confirm` key; the "enter cancels" rule stays fixed). Also `closeMsg` " esc or ? to close" (esc and ? are fixed; leave).
   - `internal/ui/detail.go:229` hint ("esc back ↑/↓ job pgup/dn text j/k next blocked") using `ScreenIssueDetail` keys.
   - `internal/ui/issuelist.go` `ilFooter` (~307-314): `ScreenIssueList` labels for move, open, search, state_next, filter_bar, sort, reload. Input-mode strings ("enter keep  esc clear") stay literal (fixed).
   - `internal/ui/masterdetail.go` `hints` (~528), `mdFooter` (~632), and the "enter for full detail" / "press a to approve" text (~424, ~618).
   - `internal/ui/timeline.go` `timelineFooter` (~473).
   - `internal/ui/stages.go:177` ("a approve · enter open") and `internal/ui/dashboard.go:547,554` box titles ("j/k  enter", "enter: open"). Box title widths must still fit: build with the effective labels and let existing `Trunc`/width tests decide.
   - `internal/ui/config.go:188` `configFooter` (const to method; `ScreenConfig` move keys, `redraw`).
   - `dashFooter`, `calmFooter`, `stagesFooter` already use `keyLabel`; leave.
4. Toasts and prompts that name a key: `internal/ui/runnow.go:51` ("Select a scanner row ..."), `internal/ui/dashfocus.go:177` ("nothing to open here", optionally name the open key when remapped, per #795), `internal/ui/keys.go`/`view.go` prompts (`[y/N]` text becomes `[<confirm>/N]` only when `confirm` is remapped; default stays `[y/N]`). Per #795: when `open` is remapped away from `enter`, enter shows a toast naming the new key only if the handler already has a branch for that; otherwise skip (keep scope small).
5. When several keys are bound, show the first (`keyLabel`), as existing footers do.
6. `docs/site/configuration.md` / `docs/proposal.md`: one sentence that help, footers and toasts show effective keys (check whether stage 5 #872 owns docs; if so skip).

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/ui/...` while iterating). Goldens: `internal/ui/testdata/*.golden`; do not run `-update` on existing ones.
- `TestHelpDefaultsUnchanged` (`internal/ui/help_test.go`): for views 0, -1, -2 and 1-6 and the scanner page, `helpLines` with `Model{}` equals the old literal output (snapshot the old text once into testdata before the refactor, or rely on existing help tests plus the unchanged goldens).
- `TestHelpRemappedRepoFile` (`internal/ui/help_remap_test.go`, new): load a config with a `keyboard:` block through `config` (tempdir, repo `.ard/config.yaml`), pass `res.Keyboard` into `keymap.NewKeyMap`, `WithKeyMap`; golden `testdata/help-remap-repo.golden` for views 1, 2, 6 shows e.g. "l  open" instead of "enter  open".
- `TestHelpRemappedLocalFile` (same file): same, but the keys come from `.ard/config.local.yaml` via `config.ApplyLocalKeyboard`; local wins over repo for one action; golden `help-remap-local.golden`.
- `TestFootersRemapped` (extend `keys_remap_test.go`): remap `open` to `l` on views 3, 4, 6, issue detail, and `confirm` to `x`; assert footer/prompt contains "l open"/"x confirm" and not "enter open".
- `TestFootersFitWidth`: for remapped long keys (e.g. `ctrl+l`, `pgdown`) every footer cell width <= terminal width at 80 cols (use the existing width helper, e.g. `lipgloss.Width`).
- `TestToastNamesEffectiveKey`: remapped `run_now` shows the new key in the runnow toast.
- Existing: all current goldens and `help_test.go` must pass unchanged with no `keyboard:` block (nil key map).
- Edge: multiple keys on an action shows the first; `space` label; fixed keys (esc, ?, ctrl+c, enter-cancels-prompt) still rendered literally.

### Risk
Medium. UI only, no migrations, security or concurrency, and no protected paths (`.ard/config.yaml`, `.github/`) touched. The risk is golden churn: help text is large and column-aligned, so a formatting slip changes default output. Open issues #901-#903 also edit `help.go`, `keys.go`, `detail.go`, `jobpage.go`; expect merge conflicts for whichever lands second.

### Size
L. Files: `internal/ui/help.go`, `view.go`, `detail.go`, `issuelist.go`, `masterdetail.go`, `timeline.go`, `stages.go`, `dashboard.go`, `config.go`, `runnow.go`, `dashfocus.go`, plus new `internal/ui/help_remap_test.go`, `testdata/help-remap-*.golden`, and edits to `keys_remap_test.go`. Roughly 600-900 changed lines, under the worker's block limit.

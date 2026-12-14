# Plan for #941

## Implementation

### Steps
1. `internal/keymap/keymap.go` (line 96, beside the dashboard `run_now`): add `sc(ScreenScanner, "run_now", "run this scanner now", "n")`. Reason: remappable key. Check that the keymap's duplicate/conflict validation and any table listing actions per screen (and `keymap_test.go` expectations) accept it.
2. `internal/ui/model.go`: add a `running bool` field to `runNowDoneMsg` (line ~186). In the `runNowDoneMsg` case (line ~322), on success with `msg.running` set, toast `<name> is running; runs again when it ends` (use `Clean(msg.name)`) instead of `msg.line`; failures keep `run scanner <name> failed: ...`. `runNowCmd` (`internal/ui/runnow.go`) gets the flag by a new variant `runNowScannerCmd(name string, running bool)`, or an extra parameter; keep the existing loop call sites working.
3. `internal/ui/scannerpage.go` `scannerKey` (~line 239, after #961's shared log viewport landed; `logAct` runs first when `m.scLog`, leave it): new case `"run_now"`: do nothing if `m.scLog`, `m.runNow == nil` or the page has no scanner name; otherwise set `m.confirmRunNow = &runNowPrompt{Name: m.scName}`, clear `m.status`, return. Add a helper `scannerBusy()` reporting whether any entry of `m.scRuns` has `Running` (not just the selected run, unlike `scRunning`). Confirmation already goes through the `confirmRunNow` branch in `internal/ui/keys.go` (~line 152), which runs before `scannerKey`; change it to call the new command with `m.scannerBusy()` when `m.scPage`. Keep `y` calling `runNow` exactly once with kind `scanner`; any other key cancels (esc included).
4. `internal/ui/view.go`: the `m.scPage` branch of `Render` (~line 237) draws no footer; its `footer()` branch (~line 132) returns early so the `m.toast`/`m.status` override at ~193 is skipped for it. Reserve the bottom row: after `renderScannerPage` pad to `h-1` (already done), then when `m.confirmRunNow != nil` append `runNowPromptLine(m, p, w)`, else when `m.toast != ""` (and not expired, as `footer()` does) append the toast line, else a blank/dim row. Do this for both runs view and log view, at 80 and 120 columns. Prefer reusing `m.footer()`: its `scPage` branch (~line 132) already builds the hint footer; extend it so `confirmRunNow` shows `{confirm} run now  any other key cancels`, the toast overrides it, and `confirmQuit` still wins. Make sure the prompt text (`Run scanner <name> now? [y/N]`) is the bottom row, not a body row, and that the existing body-row-0 prompt code in the default branch is untouched.
5. `renderScannerPage` (`scannerpage.go` ~266): add `run_now` to the row 1 hint via `m.pageHint(keymap.ScreenScanner, ...)` for the runs view only (not the log view); check `pageHint`'s signature in the same package and extend its default text, e.g. `esc back  ↑/↓ run  enter log  n run now`. Below 100 columns the hint stays `esc back`. Mirror the change in the `footer()` scanner branch.
6. `internal/ui/help.go` `scannerHelp` (~400): update the comment; replace "Nothing here changes GitHub." with a neutral description; add a `Run` section (title "Run") with a `{run_now:15}` row: queues this scanner for the next scanners tick, asks first; while it runs it queues another run; built-ins can be forced; forced runs still go through the gates (`max_open`, global cap record dropped rows; no free slot, usage limit and skipped are not recorded and the mark is consumed); while paused it runs on unpause. Remove "Unlike the dashboard: n does not run the scanner here." and drop `n` from the "do nothing" line. Check `expandHelp` handles the token for `ScreenScanner`.
7. `internal/ui/scannerhelp_test.go`: group list becomes `Move,Look,Run,Other`; the forbidden-key check must no longer flag the Run section's `n` row (skip `Run` like `Other`, or drop `"  n "` from the list).
8. `docs/proposal.md` line 596 (the scanner page bullet, containing "`n` does nothing on this page (it runs the scanner from the Next tick box)"; the issue's 581/583 numbers are stale) and the `?` help sentence in the same bullet or line 598 if it is separate: replace "n does nothing there" with the new behavior (prompt, queue while running, not in the log view, remappable, gates). Do not touch other lines (issue #907 edits the same file; expect a rebase).
9. Regenerate goldens with `go test ./internal/ui -run <name> -update` and review the diff: `scanner-help-80x24`, `scanner-help-120x40`, `scanner-page-80x24`, `scanner-page-120x40`, and new goldens for the prompt, success toast, failure toast and already-running toast (new, in both widths; use the log view for at least one).

### Network inputs
None.

### Test plan
Files: `internal/ui/scannerpage_test.go`, `internal/ui/scannerhelp_test.go`, `internal/keymap/keymap_test.go`. Command: `make lint test` (or `go test ./internal/ui ./internal/keymap`).
- n on the page: prompt `Run scanner <name> now? [y/N]` set; `y` calls the fake `runNow` once with ("scanner", name); `N`, `esc` and any other key call it zero times.
- n while a run is `Running`: after `y`, toast `<name> is running; runs again when it ends`.
- Success toast `scanner lts queued; runs on the next scanners tick`; failure toast `run scanner lts failed: boom` (fake returns error).
- n in the log view (`scLog` true): no prompt, no call.
- `runNow` nil: n does nothing.
- Built-in scanner name (e.g. stale closer): forced the same way.
- Remapped `run_now` key (via `WithKeyMap`): shown in row 1 hint and help, old `n` does nothing.
- Visibility: prompt and each toast in the last row, runs and log views, at 80x24 and 120x40; goldens as in step 9.
- Keymap: the new action is present on `ScreenScanner` and the default-keys tests still pass.
- Controller side (`internal/servecmd/runnow.go`) is unchanged; its existing tests must still pass.

### Risk
Low to medium. UI-only change plus one key map entry; no protected paths in `.ard/config.yaml` are touched by the change (docs/proposal.md is the only doc; confirm against `merge.protected_paths`). Public surface: a new remappable key action. Overlap with open issue #907 (same files: scannerpage.go, view.go, help.go, keymap.go, proposal.md), so goldens and hunks may conflict on rebase. Known limitation documented, not fixed: a forced mark is consumed silently when no slot is free, the usage limit hits or the run is skipped.

### Size
M to L (about 250 to 400 changed lines, mostly goldens). Files: internal/keymap/keymap.go, internal/keymap/keymap_test.go, internal/ui/model.go, internal/ui/runnow.go, internal/ui/keys.go, internal/ui/scannerpage.go, internal/ui/view.go, internal/ui/help.go, internal/ui/scannerhelp_test.go, internal/ui/scannerpage_test.go, docs/proposal.md, internal/ui/testdata/*.golden.

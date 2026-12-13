# Plan for #870

## Implementation

### Steps
1. `internal/ui/jobpage.go`, `jobKey(key string)`: replace `switch key` with `switch m.act(keymap.ScreenJob, key)`. Arms: `back` (was `esc`), `move_down`, `move_up`, `open` (was `enter`; body unchanged), `page_down`, `page_up`, `help` (was `?`), `quit` (was `q`). Add the `internal/keymap` import. Reason: Resolve falls back to the global map, and the registry already has job rows for move_*/page_* plus global open/back/help/quit. A remapped key triggers the action; the old key resolves to "" and does nothing.
2. `internal/ui/jobpage.go`, `renderJobPage`: build the hint from `m.keyLabel(keymap.ScreenJob, "back"|"move_down"|"move_up"|"open"|"page_up"|"page_down")` with the same text as today by default ("esc back  ↑/↓ file  enter view" stays byte-identical when the defaults apply; show the effective key otherwise). Do the same for the file-view hint. Note `keyLabel` returns the first key (`j`, not `↑`), so keep the arrows as the literal text only while the effective keys are the defaults, and show the effective key otherwise (small helper in `jobpage.go`, new, e.g. `keyHint`). Reuse #867's `keyLabel`; do not add a second helper set.
3. `internal/ui/scannerpage.go`, `scannerKey`: same switch change with `keymap.ScreenScanner` (`back`, `move_down`, `move_up`, `open`, `page_down`, `page_up`, `help`, `quit`). Update the hints in `renderScannerPage` ("esc back  ↑/↓ run  enter log") as in step 2.
4. `internal/ui/help.go`, `jobPageHelp` and the scanner page help: the rows name keys. Only change them if help already reads `keyLabel` elsewhere (see `calm.go` for the pattern); otherwise leave the static rows (goldens must not change) and record that in the PR.
5. `internal/ui/runnow.go`: no change. `runNowKey` has no key switch. Its `run_now` dispatch is already on actions in `keys.go` (`m.act(m.viewScreen(), key) == "run_now"`), and the y/N prompt uses `confirm` with enter cancelling (`keys.go`, from #867). `internal/ui/dashboard_limits.go`: no change, its `case` arms match API field names, not keys. Say so in the PR so the scope is not overstated.
6. Tests: add cases to `internal/ui/keys_remap_test.go` (see the test plan).

Fixed keys: `esc`, `?` and `ctrl+c` are owned by global actions in the registry (`fixedKeys`), so mapping them to actions is fine. No raw key literals remain in `jobKey` and `scannerKey`.

### Network inputs
None.

### Test plan
Command: `go test ./internal/ui/... ./internal/keymap/...`, then `make lint test`. File: `internal/ui/keys_remap_test.go`, following the existing `TestRemap*` helpers.
- TestRemapJobMove: job page open, `keyboard.job.move_down: 'n'`. Input `n` moves `jobFile` down; `j` does nothing.
- TestRemapJobOpen: `job.open: 'o'`. `o` opens the file view (`jobView` true, load cmd returned); `enter` does nothing. With `open` left at the default, `enter` still opens.
- TestRemapJobPageAndQuit: `page_down` / `quit` remapped. The new key scrolls / sets `confirmQuit`, the old key is inert.
- TestRemapScannerMove, TestRemapScannerOpen: same for `scSel`, `scLog`.
- TestRemapScannerBackAndHelp: `esc` still goes back and `?` still opens help, even with a remapped `global.help`. (They are fixed, so they must not be lockable.)
- TestJobScannerFootersShowRemapped: the hint shows the remapped key.
- Edge: the scanner `scLog` view ignores `move_*` for both defaults and remapped keys. A remapped `open` on a row index past the end is a no-op.
- Failure: with no `keyboard:` block, all existing goldens (`internal/ui/testdata`) pass unchanged, and `TestDefaultsNoKeyboard` still passes.

### Risk
Low. The change is inside `internal/ui` with no public interface, migration, security or concurrency impact, and touches no protected path. Risk points: the footer hint text must stay byte-identical by default, and #868 and #900 edit nearby code (#900 also touches `jobpage.go` and its tests), so land them one after another.

### Size
S to M (about 150 changed lines, mostly tests). Files: `internal/ui/jobpage.go`, `internal/ui/scannerpage.go`, `internal/ui/keys_remap_test.go`, and possibly `internal/ui/help.go`.

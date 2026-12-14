# Plan for #867

## Implementation

### Steps
1. `internal/ui/model.go` (change): add field `keys *keymap.KeyMap` to `Model`, plus `func (m Model) WithKeyMap(k *keymap.KeyMap) Model` (new). Add `func (m Model) km() *keymap.KeyMap` (new) that returns `m.keys`, or a lazily built default (`keymap.NewKeyMap(nil)`, cached in a package-level `sync.Once` var) when nil, so `New(...)` and all existing tests keep default keys. The registry lives in `internal/keymap` (not `internal/ui/keymap.go`); use `keymap.Screen*` constants, `(*KeyMap).Resolve(screen, key) (action, ok)` and `Keys(screen, name)`.
2. `internal/ui/keys.go` (new helper): `func (m Model) act(screen keymap.Screen, key string) string` returning the resolved action name or "". Add the action name constants only if the worker prefers them; plain strings matching `internal/keymap/keymap.go` `actionTable` are fine.
3. `internal/servecmd/ui.go` + `internal/servecmd/serve.go:451` (change): pass `cfg.Keyboard` (nil-safe: `cfg` may be nil, `Keyboard` may be nil) into `runWithUI` through a new `keys *keymap.KeyMap` parameter, call `.WithKeyMap(keys)` on the model. Update the `runUI` var type and the fakes in `internal/servecmd/uilog_test.go` and `uiserve_test.go`. `ApplyLocalKeyboard` is already called by configsrc, so `Resolved.Keyboard` is loaded; no config change is needed.
4. `internal/ui/keys.go` `handleKey` (change), global and dashboard parts only. Resolve once at the top: `act := m.act(screenFor(m), key)` (dashboard screen on view 1, calm on view 5, otherwise `global`; other views keep resolving through their own `case` arms, which are issues #868-#870). Convert:
   - `ctrl+c` early return: stays literal (fixed key `force_quit`; allowed by "fixed keys").
   - redraw (`"r"`, `"ctrl+l"`) -> action `redraw`.
   - config screen help/close/scroll arms (`"?"`, `"c"`, `"esc"`, `"j"`, `"down"`, `"k"`, `"up"`) -> `help`, `config`, `back`, `move_down`, `move_up` (screen `config`). Help overlay close (`?`/`esc`) -> `help`/`back`.
   - quit prompt: `y` -> action `confirm`; `enter` stays literal and means cancel (change today's `y || enter` to `confirm` only; `enter` cancels, per #795). Apply the same to `confirmUnpause`, `confirmApprove`, `confirmRunNow`, `confirmHold` (`key != "y"` -> action != `confirm`).
   - final global `switch key`: views `1`-`6` -> `view_dashboard`..`view_issue_list` (map action to view number via a small table), `tab`/`shift+tab` -> `next_view`/`prev_view`, `p` -> `pause`, `slot_up`, `slot_down`, `needs_human`, `hold`, `retry`, `approve`, `help`, `config`, `move_down`, `move_up`, `open_browser`, `prev_tab`/`next_tab` (view 3 only; leave on literals if #868 owns master_detail, noting that), `open` (view 5 toggles `calmOpen`; else `openDetail`), `back` (`calmOpen=false`), `quit`.
   - Keep the input-mode early return (`m.view == 6 && (searching || bar)`) before any resolution, so the map is suspended while typing.
   - The `n`/`enter` on `boxTick` arms -> `run_now` / `open` on screen dashboard.
   - Leave arms inside `m.detail`, `jobPage`, `scPage`, view 2/3/4/6 handlers on their current literals (other stage-3 issues).
5. `internal/ui/dashfocus.go` `dashKey` (change): switch on `m.act(keymap.ScreenDashboard, key)`: `move_left`, `move_right`, `move_down`, `move_up`, `open` (`dashEnter`), `back` (`popDash`). `dashFooter` strings (`"left/right box"`, `"j/k move"`, `"enter open"`, `"n run now"`, `"h human"`, `"a approve"`) are built from the effective keys via `m.km().Keys(...)` (join with "/", first key shown) so remapped keys show; unchanged output for defaults.
6. `internal/ui/calm.go` (change): calm has no `case` key arms of its own; its `enter`/`esc`/`j`/`k` flow through keys.go (step 4, screen `calm`). Update `calmFooter` literals the same way as step 5. `internal/ui/header.go`: the grep shows no key handler arms, only footer/hint text; replace any hard-coded key names in hint strings with `Keys(...)` lookups; if none exist, leave the file untouched and say so in the PR.
7. `internal/ui/help.go` `helpFor` (optional, only if it is cheap): show effective keys for the global/dashboard/calm rows. Defaults must render the same text so goldens stay byte-identical.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/ui/... ./internal/servecmd/... ./internal/keymap/...`).
- `TestRemapGlobalQuit` (new, `internal/ui/keys_remap_test.go`): `New(...).WithKeyMap(NewKeyMap({global:{quit:["x"]}}))`; `x` sets `confirmQuit`, `q` no longer does.
- `TestRemapNextViewAndViews`: `next_view: "n"`... pick a free key; old `tab` no longer changes view; view_calm remap to `9`.
- `TestRemapPauseSlots`: `pause` -> `P`; `p` no longer calls `ctl.Pause` (fake Controls).
- `TestRemapDashboardMove`: `dashboard.move_left: "a"`-style free key moves focus; `left` does not.
- `TestRemapOpenCalm`: `global.open: "l"` toggles `calmOpen` on view 5; `enter` does nothing.
- `TestConfirmRemap`: `confirm: "Y"`; on a hold prompt `Y` confirms, `y` cancels, `enter` always cancels; quit prompt `enter` cancels (behavior change from today; check existing tests such as `TestConfirmQuit*` in `ui_test.go`/`keys_test.go` that expect `enter` to quit and update them with the #795 rule noted in the PR).
- `TestSearchSuspendsMap`: remap `quit: "s"`... on view 6 with `il.searching`, typing the mapped key adds text and fires nothing.
- `TestDefaultsNoKeyboard`: nil keymap equals `keymap.NewKeyMap(nil)` behavior; all existing goldens in `internal/ui/testdata` pass unchanged (no regeneration).
- `internal/servecmd`: update fakes for the new `runUI` signature; add a case checking `cfg.Keyboard` reaches the model (nil-safe when `cfg` is nil).
- Edge: uppercase `H`, `space`, key lists, conflicts are already rejected by `keymap.NewKeyMap`; fixed keys `esc`, `ctrl+c`, `?` cannot be remapped.
- Done-when check: `grep -nE 'case "[^"]+"' internal/ui/keys.go internal/ui/dashfocus.go internal/ui/calm.go internal/ui/header.go` shows only fixed keys, prompt `enter`, and arms owned by #868-#870.

### Risk
Medium. Public interface change: `runWithUI`/`runUI` signature and a new `Model.WithKeyMap`. `keys.go` is shared with sibling issues #868-#870, so merge conflicts are likely. Behaviour risk: quit/unpause prompts today accept `enter` as yes; #795 says `enter` cancels, so that is an intended change and existing tests need updating. No migrations, no security-sensitive code, no concurrency beyond the cached default map (`sync.Once`). No protected paths touched.

### Size
M to L (about 250-450 changed lines, mostly tests). Files: `internal/ui/model.go`, `internal/ui/keys.go`, `internal/ui/dashfocus.go`, `internal/ui/calm.go`, `internal/ui/header.go` (maybe untouched), `internal/ui/help.go` (optional), `internal/ui/keys_remap_test.go` (new), existing `internal/ui/*_test.go` where `enter` confirmed a prompt, `internal/servecmd/ui.go`, `internal/servecmd/serve.go`, `internal/servecmd/uilog_test.go`, `internal/servecmd/uiserve_test.go`.

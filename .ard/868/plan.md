# Plan for #868

## Implementation

### Steps
1. `internal/ui/model.go` (new field + method): add `keys *keymap.KeyMap` to `Model` and `func (m Model) WithKeyMap(k *keymap.KeyMap) Model`. Add `func (m Model) action(screen keymap.Screen, key string) string`, which returns the action name from `m.keys.Resolve(screen, key)`, or "" if unmapped. When `m.keys` is nil it uses a lazily built default (`keymap.NewKeyMap(nil)`, held in a package-level `sync.Once` var), so existing tests and goldens need no setup. Also add `func (m Model) screen() keymap.Screen` mapping `m.view` to `ScreenDashboard`, `ScreenAgents`, `ScreenMasterDetail`, `ScreenTimeline`, `ScreenCalm` and `ScreenIssueList`. Reason: this is the wiring the lead flagged. Check #867 and the other open siblings first: if one has already merged and added `keys`, `WithKeyMap` or `action`, reuse it and do not add a second copy. Confirm `internal/ui` may import `internal/keymap` (the architecture test); `internal/keymap` imports no UI code.
2. `internal/servecmd/ui.go` (`runWithUI`) and its caller: pass the effective map from the loaded `config.Resolved.Keyboard` (a `*keymap.KeyMap`, built by `internal/config/keyboard.go`) with `.WithKeyMap(...)`. Guard against nil. Skip this step if a sibling already did it.
3. `internal/ui/stages.go` `stageKey`: replace the `switch key` with `switch m.action(keymap.ScreenAgents, key)` and these arms:
   - `move_left`, `move_right`
   - `move_down`, `move_up`
   - `open`
   - `why`
   - `approve`
   - `needs_human`, `hold`, `retry`
   - `open_browser`
   
   Keep the bodies unchanged. Move the view-2 arms in `keys.go` onto actions too (`wake` for `n`, `reload` for `R`, `search` for `/`); they sit in `handleKey` before `stageKey`. Change the `agents` footer text near `stages.go:470` ("h human", "H hold", "R reload", "a approve") to print `m.keys.Keys(...)` for each action, so the footer follows remaps. The default text must stay identical so the goldens do not change.
4. `internal/ui/keys.go` `handleKey`, view 4 block (timeline): switch on `m.action(keymap.ScreenTimeline, key)` for `move_down`, `move_up` and `open` (toggles `tlWhy`). `esc` stays `back`, which is fixed.
5. `internal/ui/keys.go` view 3 (master-detail) arms: `prev_tab` (`[`), `next_tab` (`]`), and `move_down`/`move_up` when `m.view == 3`. In the generic final `switch`, resolve the action with `m.action(m.screen(), key)` for views 3 and 4 and handle those actions there. Leave the other views' arms (dashboard, calm, issue list, detail, job, scanner, config) for #867, #869 and #870. Do not change them.
6. `internal/ui/logtab.go` `logKeyPress`: `switch m.action(keymap.ScreenMasterDetail, key)` with `raw_log`, `move_up`/`move_down` (scroll by 1), `page_up`, `page_down` and `follow`. Today `up` and `down` are fixed here while `j` and `k` move the list, so `move_down` and `move_up` here must keep that split. The log scrolls only on the arrow keys, so check `logKeyPress` runs before the generic list move. If one action cannot give identical default behaviour, keep the current order: `logKeyPress` first, then the generic move.
7. Input mode and prompts stay as they are: the `m.il.searching`/`m.il.bar` early return in `handleKey` runs before any lookup, and the y/N prompts keep `key != "y"` and `enter` = cancel. The `confirm` action is remappable; if the worker changes the `y` check, do it only where these files' handlers are touched. Those prompt branches are shared by every screen, so leaving them alone is acceptable. Note it in the PR if left.
8. Run a grep to confirm no `case "<key>"` literals are left in `stageKey`, `logKeyPress` and the view-3/4 branches of `handleKey` (fixed keys `esc`, `ctrl+c` and `?` excepted).

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/ui/... ./internal/servecmd/...`).
- `TestAgentsRemap` (`internal/ui/stages_test.go`): build a keymap with `agents: {hold: 'x'}`, press `x` on view 2 and expect the hold prompt. Press `H` and expect nothing.
- `TestAgentsRemapList` (same file): `open: ['enter','l']` opens issue detail with either key.
- `TestAgentsReloadWakeSearchRemap` (same file): remap `reload`, `wake` and `search`; the new keys fire and the old ones do not.
- `TestMasterDetailTabRemap` (`internal/ui/masterdetail_test.go`): `next_tab: '.'` changes the tab and `]` no longer does.
- `TestLogRemap` (`internal/ui/logtab_test.go`): `raw_log: 'V'` toggles raw. `follow: 'F'` resumes following. `page_down` remapped scrolls a page.
- `TestTimelineRemap` (`internal/ui/timeline_test.go`): `move_down: 'n'` moves the selection. `open: 'space'` toggles why. Old `enter` does nothing.
- `TestRemapInputModeSuspended` (`internal/ui/issuelist_test.go`): with `search` mapped, typing the remapped letters inside the search box adds text and fires no action.
- `TestPromptEnterCancels` (`internal/ui/hold_test.go`): remap `open` away from `enter` and confirm that `enter` on a hold prompt still cancels.
- Footer test (`stages_test.go`): a remapped `hold` shows in the agents footer.
- Edge: nil keymap behaves as the defaults. Unmapped key is a no-op.
- All existing goldens pass unchanged, with no `keyboard:` block and no `-update`.

### Risk
Medium. It is a refactor of key handling in the main UI path, with no migration, concurrency or security impact. Public interface: a new `Model.WithKeyMap` method. No protected paths from `merge.protected_paths` are touched. Main risks are behaviour drift in default keys (`up`/`down` on the log versus `j`/`k`) and merge conflicts with #867, #869 and #870 in `keys.go`.

### Size
M (about 150 to 250 changed lines including tests). Files: `internal/ui/model.go`, `internal/ui/keys.go`, `internal/ui/stages.go`, `internal/ui/logtab.go`, `internal/ui/masterdetail.go` (only if a key literal is found there; the `case` arms found there are not keys), `internal/servecmd/ui.go`, plus the `_test.go` files named above.

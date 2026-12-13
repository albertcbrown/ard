# Plan for #869

## Implementation

### Steps
1. `internal/ui/keys.go`, `viewScreen()`: no change to the view switch. Add a new helper `func (m Model) keyScreen() keymap.Screen` that returns `keymap.ScreenIssueDetail` when `m.detail` is true and otherwise `m.viewScreen()`. Reason: the detail page needs its own screen for `Resolve`, so `next_blocked`/`prev_blocked` and the detail `move_down`/`move_up` (down/up only) resolve.
2. `internal/ui/keys.go`, `handleKey`, the `if m.detail { switch key {...} }` block: compute `a := m.act(keymap.ScreenIssueDetail, key)` and `switch a` with these arms (the old key string stays out of the code):
   - `needs_human` -> `m.holdKey(m.detailIssue, labels.NeedsHuman)`; `hold` -> `labels.Hold`; `retry` -> `m.retryKey(m.detailIssue)`;
   - `back` -> `m.closeDetail()` (esc is fixed to `back`); `open_browser` -> existing `m.open(IssueURL(...))` code;
   - `next_blocked` -> `m.nextBlocked(1)`; `prev_blocked` -> `m.nextBlocked(-1)`;
   - `move_down` -> `m.detailJobMove(1)`; `move_up` -> `m.detailJobMove(-1)`;
   - `page_down` -> `m.detailScrollBy(5)`; `page_up` -> `m.detailScrollBy(-5)`;
   - `open` -> `return m, m.openJob()`; `help` -> `m.help = true`; `config` -> `m.cfgScreen, m.cfgTop = true, 0`; `quit` -> `m.confirmQuit = true`.
   Everything else stays inert, as today. `KeyMap.Resolve` in `internal/keymap/keymap.go` already falls back from a screen to the global rows, so one `m.act(keymap.ScreenIssueDetail, key)` call covers `open`, `help`, `quit`, `config`, `back`, `needs_human`, `hold`, `retry`, `open_browser`. Note `j`/`k` are `next_blocked`/`prev_blocked` on `issue_detail` and `down`/`up` are its `move_down`/`move_up`, so do not use the list screen there.
3. `internal/ui/keys.go`: nothing to do for `reload`/`search` on views 2 and 6. #868 (merged as #923) already routes them through `m.act(m.viewScreen(), key)` in the `m.view == 2 || m.view == 6` block. Leave that block alone.
4. `internal/ui/issuelist.go`, `issueListKey`: keep the `m.il.searching` block and the `m.il.bar` block exactly as they are (input mode and the filter bar are fixed keys; the registry has no `filter_bar` navigation actions). Replace the final `switch key {...}` with `switch m.act(keymap.ScreenIssueList, key)`:
   - `move_down` / `move_up` -> `m.il.sel++` / `--`; `page_down` / `page_up` -> +10 / -10;
   - `open` -> `m.openDetail(m.ilSelected()); return true`;
   - `search` -> `m.il.searching = true`;
   - `back` -> clear the search if set, `return true` (as today);
   - `state_next` / `state_prev` -> the `(state+1)%3` and `(state+2)%3` code; `filter_bar` -> `m.il.bar, m.il.barSel = true, 0`; `sort` -> next sort; `sort_reverse` -> `m.il.asc = !m.il.asc`;
   - `needs_human`, `hold`, `retry`, `approve` -> the existing closed-issue toast check (return true when the toast fires, else return false so the global handler acts).
   `default: return false`. The `k tea.KeyPressMsg` signature stays (search typing needs `k.Text`).
5. The view 2 search entry is already on actions (#868); leave it.
6. Tests: add to `internal/ui/keys_remap_test.go` (new tests, reusing `remapped` and `pressKey`), see the Test plan.
7. Run `gofmt`, `make lint test`. Goldens under `internal/ui/testdata` must not change.

### Network inputs
None.

### Test plan
Test command: `go test ./internal/ui/... ./internal/keymap/...` then `make lint test`. All in `internal/ui/keys_remap_test.go`:
- `TestRemapIssueListSort`: `issue_list: sort: ['x']`; press `s` -> `m.il.sort` unchanged; press `x` -> sort advanced.
- `TestRemapIssueListSearch`: `search: ['?']`-style free key such as `'Q'`; old `/` no longer sets `m.il.searching`; new key does. Then while searching, press a mapped letter (e.g. the remapped sort key) and expect it to be typed into `m.il.search`, not run (input mode suspends the map).
- `TestRemapIssueListOpenAndMove`: global `open: ['l']` is rejected if `filter_bar` uses `l` (conflict), so remap `issue_list.filter_bar` too; check `move_down: ['n']` moves `m.il.sel` and `j` does not.
- `TestRemapIssueListFilterAndState`: `state_next`, `filter_bar`, `sort_reverse` each fire on the new key only.
- `TestRemapIssueListHoldClosedToast`: remapped `hold` on a closed issue toasts "is closed"; old `H` does not.
- `TestRemapIssueDetailKeys`: open detail, remap `next_blocked: ['n']`, `needs_human: ['x']`, `open_browser: ['b']`; new keys work (fake `m.open` records the URL), old `j`, `h`, `o` do nothing.
- `TestRemapIssueDetailOpenAndPrompt`: `open: ['l']` opens the job; `enter` then does nothing. `confirm: ['k']`-style remap: in a hold prompt opened from detail, the new key confirms and `enter` cancels.
- `TestIssueListEnterCancelsPrompt`: a prompt opened from the list, `enter` cancels.
- Existing tests (`issuelist_test.go`, `detail_test.go`, goldens) pass unchanged; `TestDefaultsNoKeyboard` still passes.
- Static check (a test that reads `issuelist.go` and the detail block is optional): no `case "<key>":` arms remain except `enter`/`esc`/`backspace`/bar keys.
Edge cases: nil key map (defaults); `open` remapped away makes `enter` inert on both screens; `esc` and `?` cannot be unbound.

### Risk
Medium. It changes how every key on two screens is dispatched, so a wrong default row silently changes behavior; the existing goldens and tests catch that. No protected paths, migrations, security-sensitive code or concurrency. No public interface changes. #868 has merged; merge conflicts are still possible with #870, which edit `handleKey` in `internal/ui/keys.go`.

### Size
M (about 150-250 changed lines). Files: `internal/ui/keys.go`, `internal/ui/issuelist.go`, `internal/ui/keys_remap_test.go`.

# Plan for #868

## Implementation

State of main (refreshed): #867 landed the wiring. `Model.keys`, `WithKeyMap`, `km()`, `keyLabel(screen, name)` are in `internal/ui/model.go`; `viewScreen()` and `act(screen, key)` are in `internal/ui/keys.go`; `internal/servecmd/ui.go` already passes `cfg.Keyboard` to `WithKeyMap`. Reuse all of it; add none. The generic `switch act` at the end of `handleKey` already handles `move_down`, `move_up`, `open`, `prev_tab` and `next_tab` for views 3 and 4 through `m.viewScreen()`.

### Steps
1. `internal/ui/stages.go` `stageKey` (line ~483): change `switch key` to `switch m.act(keymap.ScreenAgents, key)` with arms `move_left`, `move_right`, `move_down`, `move_up`, `open`, `why`, `approve`, `needs_human`, `hold`, `retry`, `open_browser`. Keep bodies unchanged. Import `internal/keymap`. Reason: `stageKey` still switches on `"left"`, `"j"`, `"enter"`, `"w"`, `"a"`, `"h"`, `"H"`, `"t"`, `"o"`. Do not use a screen-less lookup; ScreenAgents falls back to the global actions.
2. `internal/ui/keys.go` `handleKey`, view-2 lines before `stageKey`: replace `key == "n"` with `m.act(keymap.ScreenAgents, key) == "wake"`, `key == "R" && (view 2 || view 6)` with `m.act(m.viewScreen(), key) == "reload"` (agents and issue_list both declare `reload`), and `key == "/"` with `m.act(keymap.ScreenAgents, key) == "search"`. Compute the action once per block into a local to avoid repeats.
3. `internal/ui/keys.go` view-4 block: `switch m.act(keymap.ScreenTimeline, key)` with `move_down` -> `m.tlMove(1)`, `move_up` -> `m.tlMove(-1)`, `open` -> toggle `m.tlWhy`, `back` -> `m.tlWhy = false` (`esc` is the fixed `back`). Remove the `case "esc"` literal by using `back`. Check that the view-4 `back` case still returns before the generic `back` (`calmOpen = false`), as today.
4. `internal/ui/logtab.go` `logKeyPress` (line ~362): `switch m.act(keymap.ScreenMasterDetail, key)` with `raw_log` (was `v`), `page_up`, `page_down` (scroll by `rows-1`) and `follow` (was `G`, `end`). `ScreenMasterDetail` defaults give `pgup`/`ctrl+u`, `pgdown`/`ctrl+d`, `G`/`end`, so defaults are unchanged. Arrow handling: today only `up` and `down` scroll the log while `j`/`k` move the list, and `move_down`/`move_up` bind all of `j`, `down`. Handle `move_up`/`move_down` here only when `key` is the arrow, so defaults stay byte-identical: resolve `a := m.act(...)`, and for `move_up`/`move_down` scroll only if `len(key) > 1` (a named key, not a letter). Document this one rule in a comment. Do not add log-only actions: they would conflict with `move_down` on `down` in the same screen.
5. `internal/ui/masterdetail.go`: no key arms (`case "!"` etc. are status glyphs, not keys). Touch only if a grep finds a key literal.
6. `internal/ui/stages.go` `stagesFooter` (line ~463): build the parts with `m.keyLabel(keymap.ScreenAgents, ...)` for `move_left`/`move_right`, `open`, `needs_human`, `hold`, `approve`, `reload` and `help` (global lookups fall back through `keyLabel`; confirm that `Keys(ScreenAgents, "hold")` returns the global keys, otherwise use `ScreenGlobal`). Default output must remain exactly `←/→ stage  j/k move  enter open  h human  H hold  a approve  R reload  ? help`, so goldens do not change.
7. Input mode and prompts: untouched. The `il.searching`/`il.bar` early return and the `confirm`-based y/N branches already landed in #867. Do not edit them.
8. Grep `case "` in `stageKey`, `logKeyPress` and the view-2/3/4 parts of `handleKey`: no key literals except the one `len(key) > 1` rule. The other screens (`m.detail` block, job, scanner, issue list) belong to #869 and #870; leave them.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/ui/...`). Use the `remapped` and `pressKey` helpers in `internal/ui/keys_remap_test.go`; put new tests there or beside the screen's test file.
- `TestRemapAgentsHold`: `agents: {hold: 'x'}`; `x` on view 2 opens the hold prompt, `H` does nothing.
- `TestRemapAgentsOpenList`: `open: ['enter','l']`; both open the detail; with `open: 'l'`, `enter` does nothing.
- `TestRemapAgentsMoveStageWhyApproveRetryBrowser`: remap `move_right`, `why`, `approve`, `retry`, `open_browser`; new keys fire, old do not.
- `TestRemapAgentsWakeReloadSearch`: new keys fire; old `n`, `R`, `/` do not.
- `TestRemapTimeline`: `move_down: 'n'` moves; `open: 'space'` toggles why, `enter` does not; `esc` still closes why.
- `TestRemapMasterDetailTabs`: `next_tab: '.'` works, `]` does not.
- `TestRemapLog`: `raw_log: 'V'`, `follow: 'F'`, `page_down` remapped scrolls a page; defaults `v`, `G`, `pgdown` stop.
- `TestLogArrowsStillScroll` and `TestLogJKMoveList`: defaults keep arrows scrolling the log and `j`/`k` moving the list.
- `TestAgentsFooterRemap`: remapped `hold` shows in the footer.
- Edge: nil keymap equals defaults; an unbound key is a no-op; search input (`il.searching`) ignores the map (extend `TestSearchSuspendsMap` for the agents `search` key); `enter` on a hold prompt cancels even when `open` is remapped.
- All existing goldens pass unchanged without `-update` and with no `keyboard:` block.

### Risk
Low to medium. Refactor of key dispatch in the main UI path; no migration, concurrency or security impact. No protected paths touched. Public interface: none new (`WithKeyMap` already exists). Main risks: default-key drift in the log tab (arrows versus `j`/`k`) and merge conflicts in `keys.go` with #869 and #870.

### Size
S to M (about 120 to 220 changed lines including tests). Files: `internal/ui/stages.go`, `internal/ui/keys.go`, `internal/ui/logtab.go`, `internal/ui/keys_remap_test.go`, `internal/ui/stages_test.go`, `internal/ui/timeline_test.go`, `internal/ui/logtab_test.go`, `internal/ui/masterdetail_test.go`.

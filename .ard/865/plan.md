# Plan for #865

## Implementation

### Steps
1. New `internal/ui/keymap.go` (package `ui`), no imports outside stdlib. Types: `type Screen string` with consts `ScreenGlobal="global"`, `ScreenDashboard`, `ScreenAgents`, `ScreenMasterDetail`, `ScreenTimeline`, `ScreenCalm`, `ScreenIssueList`, `ScreenIssueDetail`, `ScreenJob`, `ScreenScanner`, `ScreenConfig` (values `dashboard`, `agents`, `master_detail`, `timeline`, `calm`, `issue_list`, `issue_detail`, `job`, `scanner`, `config`); `type Action struct{ Name string; Screen Screen; Keys []string; Desc string }`; `var actionTable = []Action{...}` (new). Reason: the single registry.
2. Fill `actionTable` by reading today's handlers and copying their case arms as defaults (do not change them): `handleKey` and the cfg/help arms in `internal/ui/keys.go` (lines ~50-290: `r`/`ctrl+l` redraw, `1`-`6` views, `tab`/`shift+tab` next/prev view, `p`, `+`/`=` and `-`/`_` slots, `h`/`H`/`t`/`a`, `?`, `c`, `j`/`down`, `k`/`up`, `o`, `[`, `]`, `enter`, `esc`, `q`, `pgdown`/`ctrl+d`, `pgup`/`ctrl+u`); `issuelist.go` (~205-290: search `/`, `f`, `F`, `l`, `s`, `S`, select `space`/`x`, filter bar enter/esc/backspace); `jobpage.go` (~111-147); `scannerpage.go` (~198-226); `stages.go` (~485-525: left/right, w, a, h, H, t, o); `dashfocus.go` (~200-210); `logtab.go` (~362-372: `v`, `G`/`end`). Use shared names across screens where the meaning is the same (`open`, `move_down`, `move_up`, `page_down`, `page_up`, `back`, `quit`, `help`, `hold`, `needs_human`, `retry`, `approve`, `confirm`, `redraw`, `next_view`, `prev_view`, `search`, `sort`, ...). Same name may appear under different screens; the unique key is (screen, name). Context-dependent arms (enter, j/k, h/H/t/a in view 2 vs 6 vs detail page) become per-screen entries with the same action name. Input-mode keys (`search_accept`, y/N prompt `enter`=cancel, `esc`, `ctrl+c`, `?`) are fixed: list them in a `fixedKeys` map, not as remappable table rows (`confirm`, default `y`, is a row).
3. In `keymap.go`, key parsing: `func ParseKeys(v any) ([]string, error)` accepting a string or `[]any`/`[]string` (anything else: error), and `func NormalizeKey(s string) (string, error)`. Rules per the issue's key table: single character kept as-is (uppercase letter = Shift, `h` != `H`); `' '` and `space` normalize to `space`; names (`enter esc tab shift+tab backspace delete up down left right pgup pgdown home end f1`-`f12`) and `ctrl+x`/`alt+x` combos matched case-insensitively and lowercased; `shift+<letter>` rejected with an error whose text hints "write 'H' for Shift+h"; empty string, empty list and unknown names rejected. Errors are plain `error` values (stage 2 wraps them in `*config.Error`).
4. In `keymap.go`, resolver: `type KeyMap struct{...}` (new) built by `func NewKeyMap(overrides map[Screen]map[string][]string) (*KeyMap, error)`; with nil overrides it is the defaults. `func (k *KeyMap) Resolve(screen Screen, key string) (name string, ok bool)` looks up screen, then global, then the built-in default. `func (k *KeyMap) Keys(screen Screen, name string) []string` returns the effective keys (for later help work). Unknown screen or action name in overrides returns an error naming it.
5. In `keymap.go`, conflicts, run by `NewKeyMap` (and unit-testable via `func (k *KeyMap) Validate() []error`): (a) two actions on one key in one screen, naming both; (b) a screen key hiding a global action, naming both; (c) binding `esc`, `ctrl+c` or `?` to anything other than their fixed action, or moving their action off them, fails ("can't be unbound"). Also reject `enter` on a non-`open` action when it would leave `open` without a key on that screen (covered by (a)). Defaults must pass `Validate()` with no errors.
6. New `internal/ui/keymap_test.go` (see Test plan). Do not edit handlers, `help.go`, config loading or goldens.

### Network inputs
None. The key table is now in the issue body, so nothing needs fetching.

### Test plan
Command: `go test ./internal/ui/ -run 'Keymap|Key' ` then `make lint test`. All table-driven, in `internal/ui/keymap_test.go`.
- `TestNormalizeKey_Table`: one row per key-table row: `a`, `H`, `7`, `/`, `?`, `[`, `enter`, `esc`, `tab`, `shift+tab`, `space`, `" "` (=> `space`), `backspace`, `delete`, `up/down/left/right`, `pgup pgdown home end`, `f1`, `f12`, `ctrl+l`, `ctrl+d`, `alt+enter`, `alt+j`: valid, normalized value as expected.
- Case rules: `Enter`, `ESC`, `Ctrl+L`, `PgDown` normalize to lower case; `h` and `H` stay distinct.
- Rejects: `shift+h` (error contains `H`), `shift+tab` accepted, `f13`, `f0`, `foo`, `""`, `ctrl+`, `ctrl+ab`.
- `TestParseKeys_StringOrList`: string, list of two, empty list (error), list with a bad entry (error), number/map (error), duplicate within list.
- `TestResolve_LookupOrder`: screen override beats global override beats default; unmapped key returns ok=false; default key resolves on its own screen only.
- `TestValidate_Conflicts`: same key on two actions in one screen (error names both); screen key hiding a global action (names both); `esc`, `ctrl+c`, `?` rebinding rejected; unbinding rejected; the same key on the same action name in two different screens is fine.
- `TestRegistry_Defaults`: names unique per screen and snake_case (`^[a-z][a-z0-9_]*$`), every screen in the list is used, descriptions non-empty, every default key passes `NormalizeKey`, defaults have no conflicts, and `NewKeyMap(nil)` succeeds.
- `TestRegistry_MatchesHandlers`: for a spot-check list of (screen, key, action), e.g. (agents, `h`, `needs_human`) and (global, `tab`, `next_view`), the resolver returns the expected name.
- Golden check: `go test ./internal/ui/` passes with no files under `internal/ui/testdata` changed (`git diff --stat` shows only the two new files).

### Risk
Low. A new unexported-by-use file in one package, with no callers, no handler, config or golden changes and no protected paths (no `.ard/` or `.github/` edits). The main risk is a default that does not match a handler arm; the spot-check test and a manual review of each handler file reduce it. The action names become the config vocabulary for stage 2, so they are hard to rename later.

### Size
M. Files: `internal/ui/keymap.go` (new, about 300 lines), `internal/ui/keymap_test.go` (new, about 300 lines). Probably at the top of M; no more than a small L.

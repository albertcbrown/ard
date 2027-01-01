# Keys reference and remapping

Every key in the [command center](command-center.md) is an action with a name, and you can rebind any action except three. Press `?` in the command center for the keys of the screen you are on. The [labels page](labels.md) explains what approve, retry, hold and needs-human do to an issue. This page lists every action with its default keys and explains how to change them.

## Where remaps live

Remaps go in a `keyboard:` block: `keyboard` → `global` or a screen name → an action → one key or a list of keys.

```yaml
keyboard:
  global:
    quit: Q
    next_view: [tab, ctrl+n]
  agents:
    hold: [H, ctrl+h]
```

- `.ard/config.yaml` holds the team's keys. It is checked in.
- `.ard/config.local.yaml` holds your personal keys. It sits next to `.ard/config.yaml` in the checkout `ard serve` runs from. It is never checked in, and it may contain only `keyboard:`; any other top-level key is an error naming the file. The file is optional.

Keys merge per action. The local file wins, then `.ard/config.yaml`, then the built-in defaults. An action you do not mention keeps its default. `ard serve` and `ard config check` fail on an invalid key map.

## Key names

- A single character is written as it is. An uppercase letter means Shift plus that letter: write `H`, not `shift+h` (ard rejects `shift+h` with a hint). Single characters are case-sensitive.
- Named keys: `enter`, `esc`, `tab`, `shift+tab`, `space`, `backspace`, `delete`, `up`, `down`, `left`, `right`, `pgup`, `pgdown`, `home`, `end`. `shift+tab` is the only named Shift key.
- Function keys: `f1` to `f12`.
- `ctrl+` and `alt+` before any of the above, for example `ctrl+n` or `alt+left`.
- Names and `ctrl+`/`alt+` combinations are case-insensitive. Give one key, or a list in square brackets. A repeated key in a list is dropped.

## Keys that cannot be remapped

`esc` (back), `ctrl+c` (force quit) and `?` (help) always mean what they mean. You cannot give them to another action or unbind them. Rebinding one gives an error such as `keyboard.agents.hold: "esc" can't be rebound: it always means back`; removing one from its own action gives `keyboard.global.back: "esc" can't be unbound`.

Two more things are not mapped. `enter` on a y/N prompt always cancels; only `confirm` (default `y`) can be remapped. While you type in the search box or the filter bar, keys are not mapped: `enter` accepts, `esc` cancels and the rest is text. In the focused operator input every key is text too, and only `esc` and `ctrl+c` leave.

## Per-screen overrides

A screen entry named like a global action rebinds that action for that screen only. In the example above, `hold` is rebound on the agents screen alone. A screen key that is also a global key, without overriding that global action, is an error, because it would hide the global action.

`starter_update` is a dashboard and config screen action, default `U`, remappable under `keyboard.dashboard` and `keyboard.config`. It does nothing when there is no starter drift, and when the ard binary is older than `.ard/ard-init.lock` it only shows a toast. `starter_toggle` is keyed on the dashboard only, default `space`, and applies in the starter update dialog wherever it was opened: in the dialog it toggles the selected edited file between keep mine and replace with the starter. It cannot toggle `.ard/config.yaml` or the context docs. In the dialog, `y` applies (opens the PR) and `esc`, `n` or `q` cancel; any other key shows a toast instead of closing it. See [the command center](command-center.md#1-dashboard) and [Upgrades](operations.md#upgrades).

## Errors

A bad key map is a config error that names the key path. The formats are:

| Problem | Message |
| --- | --- |
| Two actions on one key in a scope | `keyboard.<screen>: key "<key>" is bound to both <action> and <action>` |
| A fixed key given to another action | `keyboard.<screen>.<action>: "<key>" can't be rebound: it always means <action>` |
| A fixed key taken off its action | `keyboard.<screen>.<action>: "<key>" can't be unbound` |
| A screen key shadows a global key | `keyboard.<screen>.<action>: key "<key>" hides the global action <action>` |
| Unknown action | `keyboard.<screen>.<action>: unknown action` |
| Unknown screen | `keyboard.<screen>: unknown screen` |

The operator pane added `z` and `:` as default keys. An existing key map that binds either one to another action is now a conflict, and one of the two must be rebound.

## See the effective keys

`ard config keys` prints the effective key map in the same syntax, so you can copy it back into a file. A trailing comment says where each entry comes from: `default`, `repo` (`.ard/config.yaml`) or `local` (`.ard/config.local.yaml`). An invalid key map prints nothing to stdout and exits non-zero with the errors.

```yaml
keyboard:
  global:
    quit: 'q'  # default
    open: ['enter', 'l']  # repo
    redraw: ['r', 'ctrl+l']  # local
```

## All actions

Every action, as the built-in registry defines it. The `log` scope holds the scroll keys of a log that has focus (the view 3 Log tab, a job page file and a scanner run log).

| Scope | Action | Default keys | Does |
| --- | --- | --- | --- |
| global | `quit` | `q` | ask to quit |
| global | `force_quit` | `ctrl+c` | quit at once |
| global | `help` | `?` | show or hide the key help |
| global | `back` | `esc` | go back, close or cancel |
| global | `redraw` | `r`, `ctrl+l` | redraw the screen |
| global | `confirm` | `y` | confirm a y/N prompt |
| global | `open` | `enter` | open the selected item |
| global | `next_view` | `tab` | go to the next view |
| global | `prev_view` | `shift+tab` | go to the previous view |
| global | `view_dashboard` | `1` | go to view 1, the dashboard |
| global | `view_agents` | `2` | go to view 2, the agents |
| global | `view_master_detail` | `3` | go to view 3, master-detail |
| global | `view_timeline` | `4` | go to view 4, the timeline |
| global | `view_calm` | `5` | go to view 5, the calm view |
| global | `view_issue_list` | `6` | go to view 6, the issue list |
| global | `pause` | `p` | pause or resume the loop |
| global | `slot_up` | `+`, `=` | add a worker slot |
| global | `slot_down` | `-`, `_` | remove a worker slot |
| global | `needs_human` | `h` | hold the selected issue for a human, or release it |
| global | `hold` | `H` | put the selected issue on hold, or release it |
| global | `retry` | `t` | retry the selected issue |
| global | `approve` | `a` | approve the selected plan |
| global | `open_browser` | `o` | open the selected issue or pull request in the browser |
| global | `config` | `c` | show or hide the config screen |
| global | `operator_zoom` | `z` | zoom or restore the operator pane |
| global | `operator_focus` | `:` | type to the operator |
| dashboard | `move_left` | `left` | move focus to the box on the left |
| dashboard | `move_right` | `right` | move focus to the box on the right |
| dashboard | `run_now` | `n` | run the scanner of the selected loop row now |
| dashboard | `budget_up` | `]` | raise today's spend cap by $10 |
| dashboard | `budget_down` | `[` | lower today's spend cap by $10 |
| dashboard | `full_log` | `l` | open the full controller log (serve.log) |
| dashboard | `starter_update` | `U` | apply an update of the starter .ard/ files (opens the ard-init PR) |
| config | `starter_update` | `U` | apply an update of the starter .ard/ files (opens the ard-init PR) |
| dashboard | `starter_toggle` | `space` | toggle an edited file in the starter update dialog between keep mine and replace with the starter |
| dashboard | `move_down` | `j`, `down` | move the selection down |
| dashboard | `move_up` | `k`, `up` | move the selection up |
| agents | `move_left` | `left` | go to the previous stage |
| agents | `move_right` | `right` | go to the next stage |
| agents | `why` | `w` | show or hide why the card is where it is |
| agents | `wake` | `n` | wake the stage now |
| agents | `reload` | `R` | reload the snapshot |
| agents | `search` | `/` | search the issue list |
| agents | `move_down` | `j`, `down` | move the selection down |
| agents | `move_up` | `k`, `up` | move the selection up |
| master_detail | `prev_tab` | `[` | previous detail tab |
| master_detail | `next_tab` | `]` | next detail tab |
| master_detail | `raw_log` | `v` | cycle the log view (transcript, parsed, raw) |
| master_detail | `follow` | `G`, `end` | follow the end of the log |
| master_detail | `move_down` | `j`, `down` | move the selection down |
| master_detail | `move_up` | `k`, `up` | move the selection up |
| master_detail | `page_down` | `pgdown`, `ctrl+d` | scroll a page down |
| master_detail | `page_up` | `pgup`, `ctrl+u` | scroll a page up |
| timeline | `move_down` | `j`, `down` | move the selection down |
| timeline | `move_up` | `k`, `up` | move the selection up |
| calm | `move_down` | `j`, `down` | move the selection down |
| calm | `move_up` | `k`, `up` | move the selection up |
| issue_list | `search` | `/` | search issues |
| issue_list | `reload` | `R` | reload the snapshot |
| issue_list | `state_next` | `f` | next state filter |
| issue_list | `state_prev` | `F` | previous state filter |
| issue_list | `filter_bar` | `l` | open the status and label filter bar |
| issue_list | `sort` | `s` | change the sort column |
| issue_list | `sort_reverse` | `S` | reverse the sort order |
| issue_list | `move_down` | `j`, `down` | move the selection down |
| issue_list | `move_up` | `k`, `up` | move the selection up |
| issue_list | `page_down` | `pgdown`, `ctrl+d` | scroll a page down |
| issue_list | `page_up` | `pgup`, `ctrl+u` | scroll a page up |
| issue_detail | `open_pr` | `O` | open the pull request in the browser |
| issue_detail | `next_blocked` | `j` | go to the next blocked issue |
| issue_detail | `prev_blocked` | `k` | go to the previous blocked issue |
| issue_detail | `panel_left` | `left` | focus the previous panel |
| issue_detail | `panel_right` | `right` | focus the next panel |
| issue_detail | `move_down` | `down` | select the next row, or scroll the Description down a line |
| issue_detail | `move_up` | `up` | select the previous row, or scroll the Description up a line |
| issue_detail | `scroll_top` | `home` | scroll to the top of the Description |
| issue_detail | `scroll_bottom` | `end` | scroll to the end of the Description |
| issue_detail | `full_screen` | `f` | open or close the full-page Description |
| issue_detail | `page_down` | `pgdown`, `ctrl+d` | scroll a page down |
| issue_detail | `page_up` | `pgup`, `ctrl+u` | scroll a page up |
| job | `raw_log` | `v` | cycle the log view (transcript, parsed, raw) |
| job | `follow` | `G`, `end` | follow the end of a live log |
| job | `toggle_prompt` | `i` | collapse or expand the prompt header of the log |
| job | `move_down` | `j`, `down` | move the selection down |
| job | `move_up` | `k`, `up` | move the selection up |
| job | `page_down` | `pgdown`, `ctrl+d` | scroll a page down |
| job | `page_up` | `pgup`, `ctrl+u` | scroll a page up |
| scanner | `run_now` | `n` | run this scanner now |
| scanner | `move_down` | `j`, `down` | move the selection down |
| scanner | `move_up` | `k`, `up` | move the selection up |
| scanner | `page_down` | `pgdown`, `ctrl+d` | scroll a page down |
| scanner | `page_up` | `pgup`, `ctrl+u` | scroll a page up |
| config | `move_down` | `j`, `down` | move the selection down |
| config | `move_up` | `k`, `up` | move the selection up |
| log | `autoscroll` | `s` | toggle autoscroll (follow the end of the log) |
| log | `scroll_top` | `g`, `home` | scroll to the top of the log |
| log | `scroll_bottom` | `G`, `end` | scroll to the end of the log and resume autoscroll |
| log | `full_screen` | `f` | toggle full screen of the log |
| log | `wrap` | `w` | toggle line wrap |
| log | `scroll_left` | `left` | scroll the log left (wrap off) |
| log | `scroll_right` | `right` | scroll the log right (wrap off) |
| log | `scroll_up` | `up` | scroll the log up a line |
| log | `scroll_down` | `down` | scroll the log down a line |
| log | `scroll_page_up` | `pgup`, `ctrl+u` | scroll the log up a page |
| log | `scroll_page_down` | `pgdown`, `ctrl+d` | scroll the log down a page |
| log | `filter` | `/` | filter the log by a regular expression (tab switches to search) |
| log | `search` | `ctrl+f` | highlight matches of a regular expression without hiding lines |
| log | `match_next` | `n` | jump to the next match |
| log | `match_prev` | `N` | jump to the previous match |
| log | `mark` | `m` | insert a marker at the end of a live log |

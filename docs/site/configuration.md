# Configuration reference

ard is configured by convention. A role exists because its directory exists, and `.ard/config.yaml` holds only global settings and overrides. Anything unset takes the default below. Check your file with `ard config check`; `ard serve` reads it from `origin/main`, so a change takes effect once it is merged. `ard config check --ref origin/main` checks the config as it stands at that git ref, which is what `ard serve` will read; a ref that does not resolve is an error. The full design is in the [proposal](https://github.com/albertcbrown/ard/blob/main/docs/proposal.md).

Durations are Go-style strings such as `30m` or `4h`; units are `ns`, `us`, `ms`, `s`, `m`, `h`, `d` (24 hours) and `w` (7 days), and they combine (`1h30m`, `30d`). `d` and `w` take whole numbers only. A bare number, zero, a negative value or anything under `1s` is an error. No loop interval may be under `1m`.

## Global keys

| Key | Default | Meaning |
| --- | --- | --- |
| `max_pods` | `3` | Job slots shared by all loops |
| `executor` | `local` | Where jobs run: `local` or `k8s` |
| `agent` | `claude` | The agent CLI adapter: `claude` or `kimi`. `kimi` runs only in a container, so a role that uses it needs its own Dockerfile or [`ARD_AGENT_IMAGE`](#environment-variables); it is not supported on executor `k8s` |
| `require_approval` | `true` | A worker starts only after a human adds `ard:approved` |
| `budget_usd_per_day` | `50` | Daily dollar cap for the repository (local day in the display time zone) |
| `tokens_per_day` | unset | Default daily token cap per role (`40M`, `1.5M`, `500k` or an integer). The cap is enforced when a job is claimed: a role is refused once its tokens used today reach the cap, or when the room left is less than its largest recorded job. Running jobs reserve nothing, and the count clears at local midnight in the display zone. A job that reports no tokens is not counted and is marked on the issue |
| `max_budget_usd` | `5` | Dollar cap for one job |
| `global_max_open` | `30` | Cap on open ard-filed issues across all scanners |
| `paused` | `false` | Kill switch: no new claims while true |

## Display time zone

| Key | Default | Meaning |
| --- | --- | --- |
| `display.timezone` | unset | IANA name (`America/Los_Angeles`, `Europe/Berlin`, `UTC`) for every time ard shows a person |

The zone resolves in this order: the `ARD_TIMEZONE` environment variable (one machine), `display.timezone`, the system zone (`TZ`, then `/etc/localtime`), then UTC. An unknown name is a config error and `ard serve` refuses to start. `ard serve` logs the choice once as `display.timezone source=env|config|system|fallback zone=<name>`, and keeps that zone until restarted. If serve starts paused because the config could not be loaded, the zone is taken from the first config that loads. A later change to `display.timezone` logs `display.timezone.changed restart_required=true` once. `ARD_TIMEZONE` is described under [Environment variables](#environment-variables).

It applies to the command center, close-out and digest comments, reaper notes and `serve.log`, and it sets the daily budget day: the repo and role caps roll over at local midnight in this zone (a DST day is 23 or 25 hours). Stored data stays UTC: the database, `.ard/<n>/` files and marker contents.

## Environment variables

Set these in the environment of `ard serve` (and of `ard config check`, for `ARD_AGENT_IMAGE`).

| Variable | Default | Meaning |
| --- | --- | --- |
| `ARD_TIMEZONE` | unset | Display time zone for this machine. It wins over `display.timezone` |
| `ARD_AGENT_IMAGE` | unset | Default container image for agent jobs on the `local` executor. A job that reads untrusted input and has no role Dockerfile runs in this image instead of on the host. Unset, such a job runs as a host subprocess, and a role whose agent needs a container (`kimi`) is a config error |

## Keyboard

The [command center's](command-center.md) keys can be rebound with a `keyboard:` block: `keyboard` → `global` or a screen name → an action → one key or a list of keys.

```yaml
keyboard:
  global:
    quit: Q
    next_view: [tab, ctrl+n]
  agents:
    hold: [H, ctrl+h]
```

| Key | Default | Meaning |
| --- | --- | --- |
| `keyboard.<screen>.<action>` | the built-in keys | one key or a list; an unknown screen, action or key name, or two actions on one key, is a config error naming the key path and both actions |

Personal keys go in `.ard/config.local.yaml` next to `.ard/config.yaml` in the checkout `ard serve` runs from. It may contain only `keyboard:`; any other top-level key is an error naming the file. The file is optional. Keys merge per action: the local file, then `.ard/config.yaml`, then the defaults. The local file is never checked in: this repository's `.gitignore` lists it, `ard init` adds it to yours, the worker diff guard and the committer reject any change to it, and ard never copies it into a job worktree or an agent input. `ard serve` and `ard config check` fail on an invalid key map. Without a `keyboard:` block nothing changes.

### `ard config keys`

`ard config keys` prints the effective key map in the same syntax, so you can copy it back into a file. Every action is listed. A trailing comment says where each entry comes from: `default`, `repo` (`.ard/config.yaml`) or `local` (`.ard/config.local.yaml`). An invalid key map prints nothing to stdout and exits non-zero with the errors.

```yaml
keyboard:
  global:
    quit: 'q'  # default
    open: ['enter', 'l']  # repo
    redraw: ['r', 'ctrl+l']  # local
```

`esc`, `ctrl+c` and `?` cannot be unbound. `enter` on a y/N prompt always cancels; only `confirm` (default `y`) can be remapped. While you type in the search box or the filter bar, keys are not mapped: `enter` accepts, `esc` cancels and the rest is text. The local file may hold only `keyboard:` and is never checked in.

Every action, as the built-in registry defines it. A screen entry overrides a global action of the same name for that screen only. The `log` scope holds the scroll keys of a log that has focus (the view 3 Log tab, a job page file and a scanner run log).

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
| dashboard | `move_left` | `left` | move focus to the box on the left |
| dashboard | `move_right` | `right` | move focus to the box on the right |
| dashboard | `run_now` | `n` | run the scanner of the selected loop row now |
| dashboard | `budget_up` | `]` | raise today's spend cap by $10 |
| dashboard | `budget_down` | `[` | lower today's spend cap by $10 |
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
| issue_detail | `panel_left` | `left` | focus the Jobs panel |
| issue_detail | `panel_right` | `right` | focus the Related panel |
| issue_detail | `move_down` | `down` | select the next row of the focused panel |
| issue_detail | `move_up` | `up` | select the previous row of the focused panel |
| issue_detail | `page_down` | `pgdown`, `ctrl+d` | scroll a page down |
| issue_detail | `page_up` | `pgup`, `ctrl+u` | scroll a page up |
| job | `raw_log` | `v` | cycle the log view (transcript, parsed, raw) |
| job | `follow` | `G`, `end` | follow the end of a live log |
| job | `toggle_prompt` | `i` | collapse or expand the prompt header of the log |
| job | `move_down` | `j`, `down` | move the selection down |
| job | `move_up` | `k`, `up` | move the selection up |
| job | `page_down` | `pgdown`, `ctrl+d` | scroll a page down |
| job | `page_up` | `pgup`, `ctrl+u` | scroll a page up |
| scanner | `move_down` | `j`, `down` | move the selection down |
| scanner | `move_up` | `k`, `up` | move the selection up |
| scanner | `page_down` | `pgdown`, `ctrl+d` | scroll a page down |
| scanner | `page_up` | `pgup`, `ctrl+u` | scroll a page up |
| config | `move_down` | `j`, `down` | move the selection down |
| config | `move_up` | `k`, `up` | move the selection up |
| log | `autoscroll` | `s` | toggle autoscroll (follow the end of the log) |
| log | `scroll_top` | `g`, `home` | scroll to the top of the log |
| log | `scroll_bottom` | `G`, `end` | scroll to the end of the log and resume autoscroll |
| log | `scroll_up` | `up` | scroll the log up a line |
| log | `scroll_down` | `down` | scroll the log down a line |
| log | `scroll_page_up` | `pgup`, `ctrl+u` | scroll the log up a page |
| log | `scroll_page_down` | `pgdown`, `ctrl+d` | scroll the log down a page |

## Loop intervals

| Key | Default | Meaning |
| --- | --- | --- |
| `intervals.scanners` | `4h` | How often scanners run |
| `intervals.triage` | `15m` | Triage loop poll |
| `intervals.workers` | `5m` | Worker loop poll |
| `intervals.reviewers` | `5m` | Reviewer loop poll |
| `intervals.merger` | `5m` | Merger loop poll |
| `intervals.prwatch` | `5m` | PR watch loop poll (minimum `1m`): checks ard's open pull requests for human merges, closes without merge, long-pending checks and red drafts |
| `intervals.approvals` | `1m` | Approval watch poll (minimum `1m`): one cheap search for a human adding `ard:approved` or removing `ard:needs-human` or `ard:executor:failed`; a hit wakes the loop that owns the item, so the triage interval can stay long |
| `intervals.issues` | `5m` | Issues loop poll (minimum `1m`): lists open issues from GitHub and replaces the command center cache; read-only, so it runs while paused and under `--dry-run`. `R` in the command center wakes it |
| `limits.stop_workers_pct` | `75` | 5-hour usage at which no new worker, triage or agent scanner starts and at most one `agent: claude` job runs |
| `limits.stop_all_pct` | `90` | 5-hour usage at which no new agent job starts (reviewers included) |
| `limits.weekly_stop_workers_pct_by_day` | `[20, 35, 50, 60, 70, 80, 85]` | Seven percents, one per day of the weekly window (counted from its reset time minus 7 days): on day N new workers, triage and agent scanners stop at the N-th value. Non-decreasing, each at most `limits.weekly_stop_all_pct` |
| `limits.weekly_stop_all_pct` | `90` | Weekly usage at which no new agent job starts |
| `pr_watch.pending_timeout` | `2h` | How long a required check may stay pending before the PR watch flags it (at least the interval, at most `7d`) |

The Reaper runs every minute and is not configurable.

## Intake

| Key | Default | Meaning |
| --- | --- | --- |
| `intake.mode` | `label` | `label`: only issues a maintainer labels enter triage. `all`: every human-filed issue enters |
| `intake.label` | `ard:pending` | The label that admits an issue in `label` mode. It may not be one of ard's own label names |

## Merge gate

| Key | Default | Meaning |
| --- | --- | --- |
| `merge.protected_paths` | none | A pull request touching any entry waits for human approval. There is no built-in list: removing an entry removes its gate. An entry ending in `/` is a directory prefix, anything else is a glob |
| `merge.max_updates_per_tick` | `15` | How many behind pull request branches the merger updates from `main` in one tick (at least 1). The rest wait for the next tick; a merge still ends the tick |

`ard init` writes a recommended list that includes `.github/`, `.ard/config.yaml`, `.ard/ard-init.lock`, the role directories, `CODEOWNERS`, `CLAUDE.md`, `AGENTS.md`, `.claude/`, `.mcp.json` and build and deploy files.

## Stale scanner issues

| Key | Default | Meaning |
| --- | --- | --- |
| `stale.inactive_for` | `720h` | A scanner issue untouched this long is commented on and closed |
| `stale.suppress_for` | `2160h` | How long the closed finding stays suppressed |

## Redaction

| Key | Default | Meaning |
| --- | --- | --- |
| `redact.gitleaks.enabled` | `false` | Also scan logs with gitleaks before they are committed |
| `redact.gitleaks.path` | `gitleaks` | The gitleaks binary |
| `redact.gitleaks.block_autoclose_when_missing` | `false` | Refuse to autoclose when gitleaks is enabled but missing |

## Sidecars

A sidecar is a read-only reference repository mounted for a role. `<name>` is yours to choose.

| Key | Default | Meaning |
| --- | --- | --- |
| `sidecars.<name>.repo` | required | `owner/repo` of the sidecar |
| `sidecars.<name>.ref` | `main` | Branch, tag or commit to mount |
| `roles_repo` | none | Optional shared roles repository: `{repo: owner/name, ref: <branch, tag or commit>}`. Its role directories load beneath the repo's own `.ard/`, and a local role of the same name wins. With no `ref` it follows the shared repo's default branch |

## Overrides

`overrides` maps a role path (`scanners/cve`, `triage/lead`, `workers/engineer`, `reviewers/eng-review`) to a mapping of the keys below. A role may also set `agent`, `max_budget_usd`, `budget_usd_per_day` and `tokens_per_day` to override the global values, and `network` (below). An unknown key is an error.

| Key | Default | Applies to | Meaning |
| --- | --- | --- | --- |
| `overrides` | none | all | The mapping itself |
| `every` | global `intervals.scanners` | scanners | Run interval for this scanner (an LLM scanner needs at least `24h`) |
| `max_open` | `5` | scanners | Open issues this scanner may have |
| `group_size` | `10` | scanners | Findings grouped into one issue |
| `autoclose` | `false` | scanners | Close the issue when the finding disappears (an error on an LLM scanner) |
| `route` | `pending` (executable) or `none` (LLM) | scanners | Where filed issues go: `pending` enters triage, `none` files with the scanner label only, `needs-human` files with `ard:needs-human` |
| `model` | adapter default | agents | Model name passed to the agent |
| `timeout` | `30m` | all roles | Job deadline |
| `network` | `false` | all roles | Advisory only: `ard config check` shows it, but ard does not enforce network access |
| `sidecar` | none | agents | Name of a `sidecars` entry to mount |
| `after` | none | triage | Roles whose plan sections must exist first |
| `plan_section` | none | triage | The `plan.md` heading the role owns |
| `tests` | `make test` | workers | Command the worker runs before opening a PR. `tests: ""` runs no tests |
| `max_test_fixes` | `2` | workers | Fix attempts after a red test run |
| `max_review_rounds` | `3` | workers | Review rounds before `needs-human` |
| `reviewers` | all reviewer roles | workers | Reviewer roles requested for this worker's PRs |
| `diff_warn_lines` | `2000` | workers | Changed lines above which the PR carries a large-change note |
| `diff_max_lines` | `3000` | workers | Changed lines above which the change is held for a human |
| `when.paths` | none | reviewers | Globs of changed files that call this reviewer in. An entry ending in `/` is a directory; others are globs anchored at the repo root |
| `when.triage` | none | reviewers | Triage role names; the reviewer is also called in when any of them ran on the issue. An unknown name is an error |

A reviewer with `when:` runs when any path matches or any listed triage role ran; set at least one of the two. Without `when:` it reviews every pull request.

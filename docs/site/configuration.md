# Configuration reference

ard is configured by convention. A role exists because its directory exists, and `.ard/config.yaml` holds only global settings and overrides. Anything unset takes the default below. Check your file with `ard config check`; `ard serve` reads it from `origin/main`, so a change takes effect once it is merged. The full design is in the [proposal](https://github.com/albertcbrown/ard/blob/main/docs/proposal.md).

Durations are Go-style strings such as `30m` or `4h`; `d` is not accepted, so write `720h` for 30 days. No loop interval may be under `1m`.

## Global keys

| Key | Default | Meaning |
| --- | --- | --- |
| `max_pods` | `3` | Job slots shared by all loops |
| `executor` | `local` | Where jobs run |
| `agent` | `claude` | The agent CLI adapter |
| `require_approval` | `true` | A worker starts only after a human adds `ard:approved` |
| `budget_usd_per_day` | `50` | Daily dollar cap for the repository (local day in the display time zone) |
| `tokens_per_day` | unset | Default daily token cap per role (`40M`, `1.5M`, `500k` or an integer). Tokens are recorded now; no cap is enforced yet. A job that reports no tokens is not counted and is marked on the issue |
| `max_budget_usd` | `5` | Dollar cap for one job |
| `global_max_open` | `30` | Cap on open ard-filed issues across all scanners |
| `paused` | `false` | Kill switch: no new claims while true |

## Display time zone

| Key | Default | Meaning |
| --- | --- | --- |
| `display.timezone` | unset | IANA name (`America/Los_Angeles`, `Europe/Berlin`, `UTC`) for every time ard shows a person |

The zone resolves in this order: the `ARD_TIMEZONE` environment variable (one machine), `display.timezone`, the system zone (`TZ`, then `/etc/localtime`), then UTC. An unknown name is a config error and `ard serve` refuses to start. `ard serve` logs the choice once as `display.timezone source=env|config|system|fallback zone=<name>`, and keeps that zone until restarted. If serve starts paused because the config could not be loaded, the zone is taken from the first config that loads. A later change to `display.timezone` logs `display.timezone.changed restart_required=true` once.

## Keyboard

The command center's keys can be rebound with a `keyboard:` block: `keyboard` → `global` or a screen name → an action → one key or a list of keys.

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

It applies to the command center, close-out and digest comments, reaper notes and `serve.log`, and it sets the daily budget day: the repo and role caps roll over at local midnight in this zone (a DST day is 23 or 25 hours). Stored data stays UTC: the database, `.ard/<n>/` files and marker contents.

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

`overrides` maps a role path (`scanners/cve`, `triage/lead`, `workers/engineer`, `reviewers/eng-review`) to a mapping of the keys below. A role may also set `agent`, `max_budget_usd`, `budget_usd_per_day` and `tokens_per_day` to override the global values. An unknown key is an error.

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
| `sidecar` | none | agents | Name of a `sidecars` entry to mount |
| `after` | none | triage | Roles whose plan sections must exist first |
| `plan_section` | none | triage | The `plan.md` heading the role owns |
| `tests` | `make test` | workers | Command the worker runs before opening a PR |
| `max_test_fixes` | `2` | workers | Fix attempts after a red test run |
| `max_review_rounds` | `3` | workers | Review rounds before `needs-human` |
| `reviewers` | all reviewer roles | workers | Reviewer roles requested for this worker's PRs |
| `diff_warn_lines` | `2000` | workers | Changed lines above which the PR carries a large-change note |
| `diff_max_lines` | `3000` | workers | Changed lines above which the change is held for a human |

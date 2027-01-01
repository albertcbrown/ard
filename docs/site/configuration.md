# Configuration reference

ard is configured by convention. A role exists because its directory exists, and `.ard/config.yaml` holds only global settings and overrides. Anything unset takes the default below. Check your file with `ard config check`; `ard serve` reads it from `origin/main`, so a change takes effect once it is merged. `ard config check --ref origin/main` checks the config as it stands at that git ref, which is what `ard serve` will read; a ref that does not resolve is an error. The full design is in the [proposal](https://github.com/albertcbrown/ard/blob/main/docs/proposal.md).

Durations are Go-style strings such as `30m` or `4h`; units are `ns`, `us`, `ms`, `s`, `m`, `h`, `d` (24 hours) and `w` (7 days), and they combine (`1h30m`, `30d`). `d` and `w` take whole numbers only. A bare number, zero, a negative value or anything under `1s` is an error. Loop intervals may not be under `1m`, except `intervals.mirror`, which may go down to `5s`.

## Global keys

| Key | Default | Meaning |
| --- | --- | --- |
| `max_pods` | `3` | Job slots shared by all loops |
| `executor` | `local` | Where jobs run: `local` or `k8s` ([Running on Kubernetes](kubernetes.md)) |
| `agent` | `claude` | The agent CLI adapter: `claude` or `kimi`. `kimi` runs only in a container, so a role that uses it needs its own Dockerfile or [`ARD_AGENT_IMAGE`](#environment-variables); it is not supported on executor [`k8s`](kubernetes.md#not-supported-yet) |
| `require_approval` | `true` | A worker starts only after a human adds `ard:approved` |
| `budget_usd_per_day` | `50` | Daily dollar cap for the repository (local day in the display time zone) |
| `tokens_per_day` | unset | Default daily token cap per role (`40M`, `1.5M`, `500k` or an integer). The cap is enforced when a job is claimed: a role is refused once its tokens used today reach the cap, or when the room left is less than its largest recorded job. Running jobs reserve nothing, and the count clears at local midnight in the display zone. A job that reports no tokens is not counted and is marked on the issue |
| `max_budget_usd` | `5` | Dollar cap for one job |
| `global_max_open` | `30` | Cap on open ard-filed issues across all scanners |
| `paused` | `false` | Kill switch: no new claims while true |

## Operator pane

| Key | Default | Meaning |
| --- | --- | --- |
| `ui.operator` | `on` | `on` or `off`; anything else is a config error. `off` hides the [operator pane](command-center.md#the-operator-pane), its footer hints and its help entries. Read when `ard serve` starts, so a change needs a restart |
| `operator.wake` | `[failure, needs_human]` | A list of `failure` (a failed job) and `needs_human` (`ard:needs-human` added); these are the only two values. They set which feed events are marked to wake the operator. **Nothing wakes an agent yet:** the marks are only written to the [operator event feed](operations.md#logs-and-state). `[]` marks none, an omitted or null key gives the default, and a duplicate counts once. An unknown value or an unknown key under `operator` is a config error. A config reload applies it |

## Worker order

| Key | Default | Meaning |
| --- | --- | --- |
| `workers.order` | unset | A list of worker role names that run one after another on one issue, on one branch, ending in one pull request. Unset or empty means one worker, as before |

```yaml
workers:
  order: [test-engineer, engineer]
```

`test-engineer` here is a role you create under `.ard/workers/`. An unknown role, a name listed twice, or any other key under `workers` is a config load error that names the entry, for example `workers.order[1]: unknown worker role "x" (no .ard/workers/x/ directory)`. `ard config check` lists `workers.order` when it is set.

The lead chooses the workers for one issue with `worker:` in its role file:

- A list (`worker: [test-engineer, engineer]`, 1 to 4 different names) is the exact sequence and overrides `workers.order`.
- One name as text that is last in the order runs the whole order.
- Any other single name as text runs alone.
- `[name]` always runs that worker alone.

A list with an unknown role starts no worker and the issue ends `needs-human`. The triage gate requests only the first worker, and one `ard:approved` covers all of them. Every role must exist, and when the plan needs an input a worker must fetch, every role in the sequence needs `network: true`. Only the last worker runs tests and opens the draft pull request; an earlier worker runs no tests. Review fix and conflict rounds go to the last worker. See [Hand-off between workers](labels.md#hand-off-between-workers).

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

Keys that cannot be remapped, the key-name syntax, the error formats and every action with its default keys are on [Keys reference and remapping](keys.md).

## Loop intervals

| Key | Default | Meaning |
| --- | --- | --- |
| `intervals.scanners` | `4h` | How often scanners run |
| `intervals.triage` | `1m` | Triage loop poll |
| `intervals.workers` | `5m` | Worker loop poll |
| `intervals.reviewers` | `5m` | Reviewer loop poll |
| `intervals.merger` | `5m` | Merger loop poll |
| `intervals.prwatch` | `5m` | PR watch loop poll (minimum `1m`): checks ard's open pull requests for human merges, closes without merge, long-pending checks and red drafts |
| `intervals.approvals` | `1m` | Approval watch poll (minimum `1m`): one cheap search for a human adding `ard:approved` or removing `ard:needs-human` or `ard:executor:failed`; a hit wakes the loop that owns the item, so the triage interval can stay long |
| `intervals.mirror` | `30s` | Issue mirror poll (minimum `5s`): a delta poll of issues and pull requests into the in-memory mirror the command center reads, with a full resync at start and every 30 minutes; read-only, so it runs while paused and under `--dry-run`. `R` in the command center wakes it. |
| `intervals.issues` | | Deprecated and ignored (the mirror replaced the issues loop); still accepted, and logged once as `config.deprecated_key`. Use `intervals.mirror` |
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
| `merge.protected_paths` | none | A pull request touching any entry waits for human approval. There is no built-in list: removing an entry removes its gate. An entry ending in `/` is a directory prefix, anything else is a glob. The list `ard init` recommends includes `.ard/agents/` (the operator persona). A repository with an existing `config.yaml` is not edited by `ard init`: add `.ard/agents/` by hand |
| `merge.queue_depth` | `1` | How many pull requests at the front of the merge queue the merger updates from `main` and runs CI for together (at least 1). PRs always merge in queue order, so 1 is a strict serial queue |
| `merge.head_timeout` | `30m` | How long the head of the queue may wait for pending or missing required checks (at least `5m`). The clock starts when the PR becomes the head or is updated, and a new head SHA restarts it. On expiry the PR goes to the back of its priority level, ard logs `merge.head_timeout` (WARN) once, and the next PR becomes the head |
| `merge.update` | `on_conflict` | When the merger merges `main` into a queued PR. `on_conflict`: only when GitHub reports a conflict, or when the PR's required checks are red while it is behind `main` (CI then re-runs on current `main`); a behind PR with green checks merges as it is. `always`: whenever it is behind `main`, then wait for checks on the new head (slower: every queued PR re-runs CI after each merge, but checks always ran on the exact merge result) |
| `merge.max_updates_per_tick` | | Deprecated alias of `merge.queue_depth`. It is used only when `queue_depth` is not set, and the merger logs `merge.deprecated_key` once. An old value such as `15` now means a queue depth of 15 |

`ard init` writes a recommended list that includes `.github/`, `.ard/config.yaml`, `.ard/ard-init.lock`, the role directories, `.ard/PRODUCT.md`, `.ard/VISION.md`, `.ard/TECH_STACK.md`, `CODEOWNERS`, `CLAUDE.md`, `AGENTS.md`, `.claude/`, `.mcp.json` and the `.golangci.*` linter config files.

## Triage escalation

| Key | Default | Meaning |
| --- | --- | --- |
| `triage.needs_human.min_size` | unset | A plan whose engineer size is this or larger (`S`, `M`, `L`, `XL`) gets `ard:needs-human` |
| `triage.needs_human.min_risk` | unset | The same for risk (`low`, `medium`, `high`) |
| `triage.needs_human.areas` | unset | A plan that lists any of these areas (`security`, `privacy`, `credentials`, `data-loss`, `protected-paths`) gets `ard:needs-human` |

Each key is optional, and an unset key turns that rule off. The rules run in the triage gate before it asks for approval or starts a worker, whatever `require_approval` is. With any rule set, a plan whose engineer gave no valid `size` or `risk` also gets `ard:needs-human`. Unknown keys and unknown values are rejected by `ard config check`. `ard init` writes a commented example.

```yaml
triage:
  needs_human:
    min_size: L
    min_risk: high
    areas: [security, privacy, credentials]
```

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
| `roles_repo` | none | Optional shared roles repository: `{repo: owner/name, ref: <branch, tag or commit>}`. Its role directories load beneath the repo's own `.ard/`, and a local role of the same name wins. With no `ref` it follows the shared repo's default branch. The operator persona in `.ard/agents/main/` is always read from the repository's own `.ard/`, never from the shared repo |

## Overrides

`overrides` maps a role path (`scanners/cve`, `triage/lead`, `workers/engineer`, `reviewers/eng-review`) to a mapping of the keys below. A role may also set `agent`, `max_budget_usd`, `budget_usd_per_day` and `tokens_per_day` to override the global values, and `network` (below). An unknown key is an error.

`overrides` also accepts `agents/main`, for the operator persona in `.ard/agents/main/` (installed and validated, not yet run). It is not a role: it takes only `model`, `timeout`, `max_budget_usd` and `budget_usd_per_day`, and the sentence above about `agent`, `tokens_per_day` and `network` does not apply to it. Any other key is an error, and so is the entry when `.ard/agents/main/` does not exist. Unset keys stay unset: it gets no role defaults, and the starter `config.yaml` has no entry for it.

| Key | Default | Applies to | Meaning |
| --- | --- | --- | --- |
| `overrides` | none | all | The mapping itself |
| `every` | global `intervals.scanners` | scanners | Run interval for this scanner (an LLM scanner needs at least `24h`) |
| `max_open` | `5` | scanners | Open issues this scanner may have |
| `group_size` | `10` | scanners | Findings grouped into one issue |
| `autoclose` | `false` | scanners | Close the issue when the finding disappears (an error on an LLM scanner) |
| `exclude` | scanner's built-in list (cve: `.ard`, `.worktrees`, `.claude/worktrees`, `testdata`, `vendor`, `node_modules`) | scanners with a `scan` executable | Directories the scanner skips. A list **replaces** the defaults (it is not merged); `[]` excludes nothing. Entries are clean paths relative to the repo root; a bare name matches at any depth. At most 64 entries of 200 bytes, no `..`, leading `/` or glob characters; an error on an LLM scanner. Passed to the script as `SCAN_EXCLUDE` (one entry per line, unset when the key is unset). Only `cve` reads it today; nested git checkouts are always skipped |
| `route` | `pending` (executable) or `none` (LLM) | scanners | Where filed issues go: `pending` enters triage, `none` files with the scanner label only, `needs-human` files with `ard:needs-human` |
| `model` | adapter default | agents | Model name passed to the agent |
| `timeout` | `30m` | all roles | Job deadline |
| `network` | `true` | all roles | Network access for the job. `false` is enforced for the worker test step under Docker; see [workers](roles/workers.md) and the [security model](security.md) |
| `sidecar` | none | agents | Name of a `sidecars` entry to mount |
| `after` | none | triage | Roles whose plan sections must exist first |
| `plan_section` | none | triage | The `plan.md` heading the role owns. `Tests` is reserved for the starter `lead` and `engineer`; config load rejects it, including in an existing custom role |
| `tests` | `make test` | workers | Command the worker runs before opening a PR. Applies only to the last worker of a sequence. `tests: ""` runs no tests |
| `max_test_fixes` | `2` | workers | Fix attempts after a red test run. Applies only to the last worker of a sequence |
| `max_review_rounds` | `3` | workers | Review rounds before `needs-human` |
| `reviewers` | all reviewer roles | workers | Reviewer roles requested for this worker's PRs. Applies only to the last worker of a sequence |
| `diff_warn_lines` | `2000` | workers | Changed lines above which the PR carries a large-change note |
| `diff_max_lines` | `3000` | workers | Changed lines above which the change is held for a human |
| `size_budget` | S 200, M 800, L `diff_max_lines` | workers | Map of `S`, `M`, `L` to the changed-line budget of a plan of that size; each at least 1 and at most `diff_max_lines`. A PR over its budget carries a "larger than planned" note; over twice the budget it is held (`over_plan_budget`) |
| `when.paths` | none | reviewers | Globs of changed files that call this reviewer in. An entry ending in `/` is a directory; others are globs anchored at the repo root |
| `when.triage` | none | reviewers | Triage role names; the reviewer is also called in when any of them ran on the issue. An unknown name is an error |

A reviewer with `when:` runs when any path matches or any listed triage role ran; set at least one of the two. Without `when:` it reviews every pull request.

# Operations

## Running and stopping

`ard serve` runs every loop. `ard serve --loops scanners,triage` runs only the named loops, which is how you keep merging by hand: leave out `merger`. The names are `scanners`, `stale`, `triage`, `workers`, `reviewers`, `reviewfix`, `merger`, `prwatch`, `janitor`, `reaper`, `costs`, `budget`, `disk`, `limits`, `digest`, `approvals` and `mirror`. An unknown name exits with code 2 and lists the known ones. The spending gate stays on whatever `--loops` says, and so do `costs` and `disk`: neither claims work, so naming them has no effect and leaving them out does not turn them off. A dry run (`ard serve --dry-run`) logs every side effect to a JSONL ledger instead of performing it.

What each loop does:

- `scanners` runs the configured scanners and files their findings as issues.
- `stale` runs daily. It comments on and closes scanner issues untouched for `stale.inactive_for`; the finding stays suppressed for `stale.suppress_for` (see [Configuration](configuration.md)).
- `triage`, `workers` and `reviewers` claim approved issues and pull requests and run the triage, worker and reviewer roles.
- `reviewfix` sends a worker pull request with blocking review findings back to its worker, up to `max_review_rounds`; at the cap the issue gets `ard:needs-human`.
- `merger` merges pull requests that have passed review.
- `prwatch` watches ard's own pull requests and notices one closed or changed behind ard's back. It records and notifies; it never merges.
- `janitor` tidies up after finished work.
- `reaper` kills and fails jobs that are orphaned or have stopped beating.
- `costs` writes each issue's cost table.
- `budget` and `limits` post the status-issue notices, and `disk` posts the low-disk notices.
- `digest` posts the [daily digest](#the-daily-digest).
- `approvals` watches for approvals given on GitHub.
- `mirror` feeds the command center's issue list (read-only).

In a terminal `ard serve` draws [the command center](command-center.md), where you can watch every loop, approve, hold, retry, pause (`p`) and change the [job slots](#job-slots) (`+`/`-`); `--no-ui` keeps plain logs. The page lists every key.

Send `SIGUSR1` to the process to make every loop run one tick now (waking loops, #161).

## Kill switch

Any one of these pauses all new claims (running jobs finish):

- the local pause file `~/.ard/pause/<owner>/<repo>` (owner and repo in lower case; `ard serve` creates the directory). `touch` it to pause and `rm` it to resume; its content is ignored;
- `paused: true` in the `config.yaml` in the host's working tree;
- the `ard:pause` label on the status issue;
- `paused: true` in `config.yaml` on `origin/main`.

Remove the source to resume. The `p` key in [the command center](command-center.md) creates the pause file, and when that file is the pause in force it removes it after a confirm. It never lifts the label or either `config.yaml` setting. The pause file and the local `paused` cannot be lifted from GitHub.

The switch fails closed: a status issue that cannot be read, a failed fetch of `origin/main` or a config that fails to load all count as paused. If the config cannot load when `ard serve` starts, it starts paused, says so on the status issue and retries every tick.

The costs, Reaper, budget, limits, mirror, digest and disk loops keep running while paused. The approvals watch skips its poll while paused.

## One controller per repository

A second `ard serve` for the same repository exits with an error naming the holder (process id, host and start time). The lock is a file, `~/.ard/locks/<owner>/<repo>.lock`, on the local filesystem; live and dry runs share it. Stop the first controller, or wait for it to exit, before starting another.

## Low disk

When free space on `~/.ard` (and on the clone, except with the [Kubernetes executor](kubernetes.md)) falls below 2 GiB, ard stops starting jobs. It starts again once free space is back above 3 GiB. Running jobs continue. ard posts one status-issue comment when the pause begins and one when it ends. This is separate from the kill switch.

## Job slots

The `+` and `-` keys in the command center add or remove one worker slot while `ard serve` runs. The change overrides `max_pods` in memory only: it stays between 1 and the smaller of twice `max_pods` and 16, `.ard/config.yaml` is never written, and it clears when `max_pods` on `origin/main` changes or `ard serve` restarts. Lowering the count below the number of running jobs drains: running jobs finish and the command center shows `draining`. It works under `--dry-run`.

## The status issue

ard keeps one pinned status issue per repository. Its body carries a live summary between `<!-- ard:summary:begin -->` and `<!-- ard:summary:end -->`, and it carries `ard:pause`. The `summary` loop rewrites only that section, and only when it changed, at most once every 5 minutes. Text outside the markers, including the cost table and anything you edit by hand, is left as is. Under `--dry-run` the edit is recorded in the ledger and the body is not changed.

The summary shows:

- whether ard is running, since when, the last refreshed time and the last checkpoint (the newest loop tick);
- the version and revision, and whether ard is paused and which source is in force (pause file, local `paused`, `ard:pause` label, `paused` on `origin/main`, low disk, budget or usage limit);
- one row per loop: last tick, outcome (`ok`, `error`, `skipped: paused`) and next tick;
- scanners on a failure streak, by name and count;
- job slots in use of the total, and running jobs by stage;
- issues and PRs closed in the last 24 hours (`N+` when more than 300 items had to be searched, `unknown` when the search failed).

A page that nobody updates cannot mark itself stale, so read the refreshed time: ard refreshes the block about every 5 minutes while it runs, and a refreshed time older than 15 minutes means ard is stopped or stuck. The block holds numbers, names and times only, never agent or issue text or the host name.

```
**ard is running** since 2026-12-21 07:30 UTC. Last refreshed 2026-12-21 09:30 UTC. Last checkpoint 2026-12-21 09:30 UTC.

Paused: no

| Loop | Last tick | Outcome | Next tick |
| --- | --- | --- | --- |
| triage | 2026-12-21 09:30 UTC | ok | 2026-12-21 09:31 UTC |

Scanners failing: none

Job slots: 3/4 in use (triage 1, worker 2)

Closed in the last 24 hours: 5 issues, 2 PRs
```

The `summary` loop runs only when `--loops` is not given or names it.

## Labels

`ard labels sync` creates or updates the `ard:` labels on the repository. It is the labels-only part of `ard setup` (see [Getting started](getting-started.md)).

## Logs and state

- **Logs.** Every agent run's output is committed after redaction as two files under `.ard/<issue#>/logs/`: `<stage>-<role>-<timestamp>.log`, a readable transcript, and `<stage>-<role>-<timestamp>.jsonl`, the raw stream it is rendered from (capped at 1 MiB, and secret-scanned again after rendering; if either file is flagged, both are withheld). With `--no-ui` (or when output is not a terminal) the controller logs to stderr as structured lines; `--log-level debug` shows more. With [the command center](command-center.md), logs go to `~/.ard/logs/<owner>/<repo>/serve.log` instead (rotated to `serve.log.1` at 10 MiB); the path is shown on the config screen and printed when you quit. The [janitor](#janitor) deletes the committed logs of long-closed issues.
- **Scanner health.** The controller logs `scanner.failing` (Warn) once when a scanner has failed 2 runs in a row (`outcome=error`) and `scanner.recovered` (Info) when it next succeeds. The count is kept per scanner in its state database, so it survives restarts and works for `every: 1d` scanners.
  When a scan starts and then fails (non-zero exit or timeout), `scanner.scan_failed` also carries `log=<path of the job log>` and, for the last 5 non-empty lines of that log, `tail=` (joined with ` | `, each line cut to 200 characters). `tail` appears only when the log was redacted and secret-scanned and no scan flagged it; a flagged, unredacted or missing log leaves it out. `scanner.failing` carries the same `log=` and `tail=` when its last error was such a failure. The scanner page in the command center shows the newest failed run's log name and the same tail. The failure notice on the status issue still carries no job text: it adds only the exit code and the log file's base name, for example "exit 1; log `scanner-cve-20261220T050920Z.log` on the ard host", which you find under `~/.ard/logs/<owner>/<repo>/noissue/`.
- **Operator event feed.** While `ard serve` shows the command center with the local executor, the controller writes a feed of what is happening: stored controller events, issue mirror changes and warn and error log records. No agent, model call or GitHub call is involved, and nothing is woken. It goes to `~/.ard/state/<owner>/<repo>/agents/main/data/events.jsonl` (`state-dryrun/` under `--dry-run`), mode 0600, rotated to `events.jsonl.1` at 5 MiB with one kept. Text is redacted, issue refs and mentions are neutralised as in close-out, and every line is marked `"untrusted":true`. A record the scan flags, or that cannot be redacted, is dropped and logged as `operator.record_withheld` (source and rule ids only). Each line has a tier: `shown`, `silent`, or `wake` (set by `operator.wake`; nothing acts on it yet). Stored events resume after a restart without duplicates or gaps (the first start replays nothing); mirror changes and log records are best effort and are lost while serve is down. Without the command center or with a non-local executor the feed does not start and `operator.not_started` is logged.
- **State directory.** `~/.ard/` on the host holds the config snapshots (`config/`), scanner state (`state/<owner>/<repo>/<scanner>.db`), job worktrees, logs (`logs/`) and the leader locks (`locks/`). It is a cache: GitHub is the truth.

## The Reaper and failure causes

The Reaper runs every minute. It marks a job that died or ran over time `ard:executor:failed` with a cause (except `usage_limit`, which is not a failure), keeps its worktree and log for 24 hours (`ard:keep` extends that) and cleans up. Causes:

| Cause | Meaning |
| --- | --- |
| `heartbeat_quiet` | No log output for 10 minutes |
| `deadline` | The job ran past its `timeout` |
| `controller_restart` | The job was orphaned across a restart |
| `no_process` | The job never started or its process vanished |
| `rate_limit` | The agent reported a transient API error; retried once automatically |
| `evicted` | The Kubernetes Pod was evicted, deleted or never scheduled; retried once automatically (see [Running on Kubernetes](kubernetes.md)) |
| `outside_write` | A host job wrote outside its worktree |
| `clone_failed` | Preparing the worktree failed at git or clone |
| `push_transient` | A push or fetch hit a GitHub 5xx or network error that outlasted the retries |
| `push_protected` | GitHub refused the push (GH006): branch protection blocks the App; never retried |
| `inputs_too_large` | The job's inputs exceed what a pod manifest carries; never retried |
| `pr_create_failed` | The branch was pushed but GitHub would not open the pull request; removing the label makes the loop open it |
| `usage_limit` | Not a failure; retried when the limit resets |

To retry a failed job, remove `ard:executor:failed` from the issue (see [Labels and issue states](labels.md)).

## Usage limits

When an agent reports its usage limit is exhausted, ard records it and stops starting jobs for that agent until the limit resets, instead of failing each job. `budget_usd_per_day` and `max_budget_usd` cap spending in dollars.

## The cost table

ard writes a cost table into each issue body, between ard-owned markers, from recorded usage (#172). Do not edit it by hand; ard rewrites it.

## The daily digest

The `digest` loop posts one status-issue comment a day, "daily digest for <date> (<zone>)", covering the previous full day in the display time zone: open issues per `ard:` label, jobs run, failures split by role, and spend. Three more sections follow, using issue and PR numbers and label names only (never titles or text), at most 20 rows each with an "and N more" line, and `none` when empty:

- **Shipped**: PRs ard merged that day and issues closed as completed, as `#n · PR #p · $cost` (the issue's total cost).
- **Waiting on you**: now, one row per open issue or PR with `ard:needs-human`, `ard:executor:failed`, `ard:needs-approval` (a PR with a protected path) or a worker request awaiting `ard:approved`, with the reason and the time since it last changed (GitHub does not give the time a label was added). Longest wait first.
- **Progress**: merged PRs, cost per merged PR, and the median time from `ard:pending` to a PR opened, for PRs opened that day. "PR opened" is the end of the job that carried the PR, and "pending" is the creation of the issue's first triage job, so the median is an estimate. The proposal's "no human code edits" metric is not recorded locally and is not reported.

A restart does not post it again. Set the zone with `display.timezone` or `ARD_TIMEZONE` ([Configuration](configuration.md)). Leave `digest` out of `--loops` to turn it off.

## Janitor

The `janitor` loop wakes daily and, every 30 days, deletes `.ard/<issue#>/` (plans and committed logs) for issues closed more than 90 days ago. The deletion is a commit through the main committer, which only touches an issue's own directory, so `.ard/config.yaml` and the role directories are never affected. Git history keeps the deleted files.

## Upgrades

Build the new `ard`, stop `ard serve` and start the new binary. Run `ard config check` first, because a new release may reject a key the old one accepted. Review the release for changes to the starter roles. ard tells you when its built-in starters have moved ahead of `.ard/`, and proposes the update as a pull request.

### How an upgrade reaches the repository

`ard init --pr`, or the `U` key in the [command center](command-center.md#1-dashboard), opens a pull request from the `ard-init` branch. ard never writes `main`: a human must merge the pull request, using Squash or a merge commit (never fast-forward or rebase, as in [Getting started](getting-started.md)). Nothing takes effect until it is merged, because `ard serve` reads `origin/main`.

`ard init`, the pull request body and the `U` dialog say when a proposed role needs `ARD_AGENT_IMAGE` (it is skipped on the `local` executor until that is set).

The pull request updates only starter files you have not edited, leaves edited files alone (it prints a diff against the starter instead) and never deletes. The context docs (`PRODUCT.md`, `VISION.md`, `TECH_STACK.md`) are created only when missing and never drift.

The same pull request adds any missing operator persona files in `.ard/agents/main/` (installed and validated, not yet run); drift reports them as `missing`, with a notice, never a warning. It does not edit an existing `config.yaml`, so add `.ard/agents/` to `merge.protected_paths` by hand. Upgrade every `ard` that loads the config before you add an `agents/main` override, because an older binary rejects it.

To replace an edited file with the starter, for example one you hand-synced once without updating the lock, press `space` on it in the `U` dialog, or run `ard init --pr --replace <path>` (repeatable; needs `--pr`). The file is written as the starter and its hash in the lock is updated, so later starter changes apply to it automatically. The PR body lists each replaced file with its diff. `.ard/config.yaml` and the context docs are always yours: `--replace` refuses them with an error. A path that is not edited on main is ignored with a note.

### Drift states

| State | Meaning |
| --- | --- |
| `current` | The file's content and executable bit equal the starter. |
| `starter_updated` | It differs from the starter but still matches the hash in the lock: you did not edit it, the starter moved. `ard init` updates it. |
| `edited_and_starter_changed` | It differs from the starter and from the lock hash, or has no lock entry: you edited it. `ard init` leaves it alone and shows the diff. |
| `missing` | The starter has it and the repository does not. `ard init` adds it. |
| `dropped` | The lock lists it but the starter no longer has it. It stays in place; delete it by hand. |
| `binary_older` | Not a per-file state: the running binary is older than the version in the lock, so no per-file check is made. Upgrade ard. |

A drifted file is a `warning` when it is executable or read by an enabled role (`scan`, `aid`, `Dockerfile`, and any file in an enabled scanner or reviewer directory except `prompt.txt`, `config.yaml` and `*.md`). Every other drifted file is a `notice`.

### The lock

`.ard/ard-init.lock` records the ard version and the sha256 of each starter file `ard init` wrote or found identical. "You edited it" means the file's hash differs from the lock's hash; "the starter changed" means it differs from the built-in starter. A hand-edited or invalid lock never fails the check: bad entries are ignored and the file counts as edited. Do not edit the lock. Versions compare as `vMAJOR.MINOR.PATCH`; a dev build or an empty lock version is never "older".

### Where drift is reported

- The `starter` row of `ard setup --check` reads `origin/main`. It is `ok` (`no drift`) or an info row that never changes the exit code.
- The `starter:` line of `ard config check` reads the working tree, or `--ref`.

Both print one of: `ok`; `drift: N files (W warnings); run ard init --pr`; `binary older than .ard/ard-init.lock (vX); no drift check`.

`ard serve` logs one `starter.drift` event per new config snapshot (counts per state, warnings and notices) and, when an update is proposed, posts one status-issue comment per drift set. The command center shows a notice and the `U` key; see [the command center](command-center.md#1-dashboard) and [keys](keys.md).

## Backups and rebuilding

Everything that matters is in GitHub (issues, labels, `.ard/`; the [janitor](#janitor) prunes old `.ard/<issue#>/` directories, which stay in git history). `~/.ard/state/` can be deleted. To rebuild a scanner's state from its issues, stop `ard serve` and run:

```sh
ard rebuild-state cve
```

To rebuild a damaged clone, stop `ard serve`, delete the damaged clone under `~/.ard/`, and start `ard serve` again. Nothing in the clone is the only copy of anything.

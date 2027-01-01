# The command center

The command center is the terminal screen `ard serve` draws. It shows what every loop and agent is doing, and it is where you approve a plan, hold an issue, retry a failure, pause the loop and run a loop or scanner now. Anything that changes GitHub asks `y/N` first.

This page is an overview. For rebinding keys and the full key table, see [Keys reference and remapping](keys.md). Press `?` in the command center for the keys of the screen you are on.

## Starting it

| Command | Result |
| --- | --- |
| `ard serve` | Draws the command center only when stdin and stdout are both a terminal and `TERM` is set and is not `dumb`. Otherwise it prints plain log lines as before. |
| `ard serve --ui` | Always draws it. It exits with an error if there is no terminal, or `TERM` is empty or `dumb`. |
| `ard serve --no-ui` | Never draws it; keeps the plain log output. |

`--ui` and `--no-ui` cannot be used together.

While the screen is up, the controller's log lines would garble it, so they go to `~/.ard/logs/<owner>/<repo>/serve.log` instead. The Recent events box on the dashboard shows that path, and `l` opens the log in the viewer, and ard prints `logs: <path>` when you quit.

## The header

Every view starts with two rows.

- **Row 1:** `Ard`, the version, the repository, the current view as `[3 Master-detail]`, `host` when agent jobs run on this machine without a container, `docker: unavailable` (red) while the local executor cannot reach the Docker daemon (width 100 and up), and, at the right, three host meters: `cpu`, `mem` and `disk` (free space on the most constrained volume).
- **Row 2:** ard's health word, the time in your [display time zone](configuration.md#display-time-zone), `today $spent/$cap`, and the latest usage-limit readings (`5h 92% · 7d 11%`). The health word is `ok`, `paused` (the loop is paused) or `limited` (a usage limit blocks work).

The meters turn yellow (marked `?`) and red (marked `!`) so a problem shows even without colour:

| Meter | Yellow | Red |
| --- | --- | --- |
| `cpu` | 70% or more | 90% or more |
| `mem` | 80% or more | 90% or more |
| `disk` | under 20 GiB free, or under 15% on a volume smaller than 1 TiB | under 5 GiB free, or under 10% on a volume smaller than 1 TiB |

A level falls back only after the reading recovers a little (for example CPU below 65%), so the meters do not flicker. A reading ard cannot take shows `-`.

Separately from these colours, the pool stops starting new jobs when free disk drops below 2 GiB, and starts again above 3 GiB. Running jobs are not stopped.

On wide terminals (160 columns and up) each meter also shows a short history sparkline and, for CPU, ard's own share as `(ard 18%)`. Narrower terminals show shorter forms: below 120 columns memory is a percentage and disk drops "free", and below 60 columns healthy meters are hidden so only yellow and red ones remain. Under the [Kubernetes executor](kubernetes.md) jobs run in pods, not on this machine, so the meters are not shown.

## The views

Press `1` to `6`, or `tab` and `shift+tab`, to switch views. The wide layouts need 140 columns; 100 to 139 columns stack the boxes in two columns, and below 100 columns a narrow layout drops the less important boxes.

### 1 Dashboard

Everything at once, in boxes: open issues that carry an `ard:` label, a summary of the selected issue, the running job slots, a per-role Jobs table with spend, Budget & limits, Next tick and Recent events.

- **Focus.** `left` and `right` move focus between boxes; the focused box has the heavy border. `j`/`k` move the selection inside it, `enter` opens what is selected (an issue, a running job's issue, or the issue a recent event names) and `esc` returns with focus and selection restored.
- **Next tick.** One line per loop with a live countdown to its next tick (or `due`, `running`, `paused`) and how often it runs. The `scanners` row expands into one row per scanner with its open issues (`open` column, `M/X`: open issues against `max_open`), its last run and next due time. While a scanner is held at `max_open` its `last` cell reads `full` instead of the age, and `cap` when it is held at `global_max_open`; the mark stays until a run with another outcome is recorded. In a narrow box `every` is dropped first, then `open`. `enter` on a scanner row opens its page, with the run log. A scanner whose last runs ended in `outcome=error` shows `fail×N` after its name, and once it has failed twice in a row one warning line (`! scanner <name> failing (N runs)`) heads the box until the scanner next succeeds. A role that `ard serve` skips because its Dockerfile needs `ARD_AGENT_IMAGE` (none is set) adds a line `! <name> skipped: needs ARD_AGENT_IMAGE` at the top of the box.
- **Run now.** Select a row in Next tick and press `n`. On a loop row it wakes that loop at once, with no prompt, because a wake costs nothing; on the `scanners` row it runs only the scanners that are due. On a single scanner it asks `Run scanner <name> now? [y/N]`, because a scanner can cost money, and on `y` forces that scanner on the next tick.
- **Spend cap.** `]` raises and `[` lowers today's spend cap by $10. (In the Master-detail view the same keys switch tab.)
- **Full log.** `l` opens `serve.log` in the log viewer (the same scroll, wrap and filter keys as a job log), `esc` returns. It shows the last 1 MiB and follows the end. The hint in the Recent events title shows the key you set under `keyboard:`, and is hidden when there is no log path.
- **Starter update.** When the starter `.ard/` role files are behind the built-in starters, a notice above the boxes says how many files and warnings, and `U` (`starter_update`) opens a dialog listing what would change: files to update, new files, edited files left alone (`enter` shows each starter diff) and dropped files. The dialog shows its action line at the top and bottom, such as `y  apply: open the ard-init PR (31 files)   enter  view diff   esc  cancel`. `y` applies it: it opens the `ard-init` PR, the same as `ard init --pr`. Only `esc`, `n` and `q` cancel; any other key toasts `press y to apply or esc to cancel` and keeps the dialog open. `U` also opens it from the config screen, and `esc` returns there; an edited file is overwritten only when you toggle it (below), and under `--dry-run` only the ledger records it. If `ard-init` already exists, nothing is pushed and the existing PR is shown. Merge the PR to clear the notice. The dialog also names proposed roles that will be skipped until `ARD_AGENT_IMAGE` is set.
  - *Notice.* `starter roles: N files behind (W warnings) — U to apply an update`, in the dim style. Each warning adds one line in the warning style, such as `! scanners/cve: scan is behind the starter`. After a proposal the notice reads `update proposed in PR #N` until a snapshot shows no drift. The `starter update` key hint shows in the dashboard focus hints only when there is drift.
  - *Older binary.* "ard binary is older than .ard/ard-init.lock; upgrade ard" in the warning style; `U` then only shows that toast. With no drift, `U` toasts `starter roles are up to date`.
  - *Replace an edited file.* In the "edited, left alone" list, `space` (`starter_toggle`) toggles the selected file between keep mine (the default) and replace with the starter. A toggled row reads `[replace] <path>` in the warning style, and `enter` still shows the diff. The line before the footer counts what `y` will do, such as `Apply: 31 files, replacing 2 edited files with the starter`. A replaced file is written as the starter and its hash in `.ard/ard-init.lock` is updated, so later starter changes apply to it. `.ard/config.yaml` and the context docs (`PRODUCT.md`, `VISION.md`, `TECH_STACK.md`) cannot be toggled; their rows say they are yours. The change still goes through the `ard-init` PR.
  - *Dialog.* The default is No: `y` applies, `esc`, `n` and `q` cancel, and any other key toasts `press y to apply or esc to cancel` and keeps the dialog open. A second request while one runs is refused.
  - *Results.* Toasts read `opened PR #N: <url>` followed by `Merge it to apply. Nothing changes until it's merged.`, `nothing to propose: only edited files differ` or the existing-branch message (see [troubleshooting](troubleshooting.md#ard-init-branch-already-exists)). Under `--dry-run`: `dry-run: would open the ard-init PR (see the ledger)`. A human must merge the PR; that clears the notice. See [Upgrades](operations.md#upgrades).
- **Pool size.** `+` and `-` raise and lower the number of job slots until the next restart. `.ard/config.yaml` is never written, and running jobs are never killed.

### 2 Agents

What each agent is doing, by stage, as six columns: **Waiting on you**, **Intake** (scanners above triage), **Work**, **Review**, **Merge · CI** and **Done · 24h**. Each card is an issue (or a pull request, shown as `PR#n`) with its role, status, cost and title. Work that is ready but waiting shows its place in line, such as `pending 1st`, or `pending · limit` / `pending · budget` when a usage limit or the budget holds it.

`left` and `right` move between stages, `j`/`k` between cards, `w` shows why a card sits where it does, and `n` wakes the selected column's loop (or runs the selected scanner after a prompt). `enter` opens the issue. Below 100 columns the columns collapse to a one-line stage strip.

Done · 24h lists only issues closed as completed in the last 24 hours that ard worked on.

### 3 Master-detail

The issue list on the left and details of the selected issue on the right, with tabs **Why**, **Plan**, **Jobs**, **Log** and **Labels** (`[` and `]` switch tab). **Why** says in plain words what, if anything, you need to do.

The **Log** tab is a live timeline of the controller's events for the issue interleaved with the agent's own output (thinking, text, tool calls and results). `v` cycles the transcript, parsed and raw views, and `s` toggles autoscroll. While a job runs you see its output as it arrives; once it finishes you see only the committed, redacted raw stream (the `.jsonl` beside the readable `.log`), or a note that it is not committed yet. The command center never shows an unredacted log of a finished job.

`enter` opens the issue's own page: facts, description, jobs table (oldest first) and the Related panel. From the jobs table `enter` opens a job page with its details and its files (close-out, log, prompt and costs). See [Issue detail, jobs and logs](command-center/issue-and-job-pages.md).

### 4 Timeline

Time-based. It shows when each loop ticks next, on a scale from now to ten minutes ahead, the running jobs and queued ones along a time axis, a horizon of the next eight hours for the usage-limit windows, the budget reset and any pause, the Jobs list, and **Not workable**: the issues that are blocked, need approval or are waiting, each with its reason. `j`/`k` select an item and `enter` says why.

### 5 Calm

A quiet view for leaving on a second screen. It says in one sentence whether ard is working or something needs you, then shows a **Do next** card for the most important item, the other items waiting on you and on others, what is running, the next ticks and the session cost. `j`/`k` choose an item, `enter` expands it, and `a`, `h`, `H`, `t` and `o` act on it as elsewhere.

### 6 Issue list

A table of the open issues and those closed in the last 7 days (at most 200). Columns are `#`, Title, Labels, Assignee, Status and Total cost; Assignee and Labels drop on narrow terminals. Status is ard's word for the issue: `running`, `pending`, `waiting`, `needs-you`, `failed`, `held`, `done`, `closed` or `-`. [Labels and issue states](labels.md) maps each word to labels.

- `/` searches titles and bodies as you type (plain text, any case). `enter` keeps the query, `esc` clears it.
- `f` and `F` cycle open (the default), closed and all.
- `l` opens a filter bar to pick statuses and one label.
- `s` cycles the sort column (number, title, status, cost, updated) and `S` reverses it.
- `R` reloads from GitHub.

Search and filters live only in this view; in view 2, `/` jumps here.

## Acting on an issue

On a selected open issue, in the lists and on the issue page:

| Key | Does |
| --- | --- |
| `a` | approve a plan that waits for approval (adds `ard:approved`) |
| `t` | retry a failed issue |
| `h` | hold the issue for a human (`ard:needs-human`), or release it |
| `H` | put the issue on hold (`ard:hold`), or release it |
| `o` | open the issue in the browser (`O` the pull request, on the issue page) |

Each asks `y/N` before it touches GitHub, and a closed issue refuses with `#N is closed`. The issue page is described in [Issue detail, jobs and logs](command-center/issue-and-job-pages.md#the-issue-page).

`p` pauses all new claims by writing the local pause file (`~/.ard/pause/<owner>/<repo>`), and `p` again, with a prompt, removes it. If something else holds the loop paused, such as `ard:pause` on the status issue or `paused: true` in the configuration, a toast says what to lift; see [Kill switch](operations.md#kill-switch).

## The operator pane

Under every screen the command center docks an operator pane. It is a placeholder for now: a conversation area that shows the event feed when the persona is present, and an input line. Nothing can be sent yet, and `enter` does nothing.

- **Size.** About 30% of the height and at least 8 rows from 20 rows up. From 9 to 19 rows it is one status line under the screen. At 8 rows or fewer, or under 20 columns, there is no pane. The `?` help hides it.
- **Typing.** `:` (`operator_focus`) moves the keyboard to the input. Every key is then text, including `q`, `?` and `z`. Only `esc` (leave, keeping the text) and `ctrl+c` (quit) act. On the one-line pane, `:` also zooms the pane.
- **Zoom.** `z` (`operator_zoom`) gives the pane the whole screen, and `z` or `esc` restores the screen with its selection and scroll as they were. While the pane is zoomed and not focused, only `z`, `esc`, `:`, `?`, quit, redraw and `ctrl+c` act.
- `z` and `:` are ordinary text in the issue search box and the filter bars, and do nothing on the help overlay, the starter dialog or a y/N prompt.
- **Event feed.** With the operator persona present, the pane shows the controller's [event feed](operations.md#logs-and-state) as dim lines: `HH:MM  #1342  closed out`. Records for one issue within 30 seconds of a line's first record join that line (`3 events: a · b · c`), identical items merge as `×3`, and at most 3 distinct items show, then `· +N more`. `silent` events are never shown, and the history starts empty on each serve start.
- **No persona.** Without `.ard/agents/main/`, the pane shows ``operator: run `ard init` to add the operator persona`` and still docks, zooms and takes focus.
- **Off.** `ui.operator: off` removes the pane, its footer hints and help entries; `z` and `:` only show a message that the operator is off. See the [configuration row](configuration.md#operator-pane).

The footer row of each screen shows `: operator  z zoom` (the effective keys) at the right edge when it fits; the screen's own hints give way first.

## The config screen and help

`c` opens the config screen, a read-only summary of this `ard serve`: the repository, ard's version, dry-run, the executor (with a warning, and what a host job can reach, when jobs run on the host without a container), which model credential is in use (names only, never values), the pool size and pause file state, loop intervals and scanners, usage-limit thresholds and latest readings, the roles with their agent and model, and the host volumes and thresholds behind the header meters. `j`/`k` scroll, `esc` or `c` closes it. For each skipped role (its Dockerfile needs an agent image and none is set) the Executor section adds a warning with the fix; for a reviewer it says pull requests get no review from it.

When the starter files are behind, the config screen also has a "Starter roles" section with the same drift summary and warnings as the dashboard notice (counts only; the edited files are named in the dialog), `U` opens the starter update dialog from there, and the footer hint and help list it. With no drift the section and the hint are hidden, and `U` toasts that the roles are up to date.

The config screen also shows an `operator  on` or `operator  off` row. `?` opens help for the current screen, and `?` or `esc` closes it. Every help page has an Operator section for `:`, `z` and `esc`. While the operator input is focused, `q` and `?` are text. `q` asks before quitting and `ctrl+c` quits at once; stopping the command center stops `ard serve`.

## Stuck loops

When a loop's tick runs longer than its deadline plus a 30 second grace period, ard logs `loop.overrun` (a warning, once per tick) with the loop name, tick number and elapsed time, and the loop's row shows `overrun` instead of `running` until the tick ends. Other loops keep ticking.

## Merge queue position

The merger merges PRs in a serial queue. In the issue detail, the status line of an issue whose pull request is queued ends with `merge queue #N`; `#1 (head)` is the PR that is updated and merged next. A PR that is not queued shows nothing.

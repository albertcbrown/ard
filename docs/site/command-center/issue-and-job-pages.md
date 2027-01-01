# Issue detail, jobs and logs

Two pages sit below the lists of the [command center](../command-center.md): the **issue page**, with everything ard knows about one issue, and the **job page**, with one agent run and its files. Both are read-only apart from the actions on the issue page, and each action asks `y/N` first.

Keys below are the defaults. If you rebound any, see [Keyboard](../configuration.md#keyboard); press `?` on a page for the keys in effect.

## The issue page

Open it with `enter` on an issue in any view. The title row shows `ard › <repo> › #N` and the title; the row under it shows the state, such as `! BLOCKED`, `~ WAITING`, `open · not blocked` or how and when the issue closed. On a terminal 100 columns wide or more the title row also lists the keys; narrower, it shows only `esc back`.

### What is on it

| Panel | Shows |
| --- | --- |
| **Facts** | The issue link, the plan link when a plan waits for approval, the reporter and the pull request (`no PR` if none), the labels (`ard:` labels first) and totals for the issue's jobs. |
| **Description** | The issue body as plain text. Focus it to scroll it or read it full page; see [Reading the description](#reading-the-description). |
| **Jobs & cost** | One row per job, oldest first. The right of the title shows the issue's lifetime cost; below the rows, lifetime cost and this session's cost across all issues. |
| **Related** | Issues and pull requests tied to this one (see below). |
| **Why ard stopped**, **What you should do**, **What ard said** | Open issues only: the rule that holds the issue, the step that clears it, and what ard recorded (close-out and blocking reason). |

On wide terminals (120 columns and up) the panels sit in two columns; otherwise they stack and the lower ones are cut off with `…` when the terminal is short. A closed issue shows no Why/Do/Said panels. An issue older than the closed-issue cache (7 days or 200 issues) shows only what ard still has, with a note that the description, labels and reporter are not kept.

### The jobs table

Columns are `#`, `start`, `stage:role`, `try`, `status`, `took` and `cost`. A running job shows its live duration and `—` for cost until it finishes. `up`/`down` move the selection, and `enter` opens the selected job's [job page](#the-job-page).

### Reading the description

- `right` moves focus Jobs → Related → Description and wraps around; `left` goes the other way. A panel that is not there (no Related rows, no description) is skipped.
- On the focused Description, `up`/`down` scroll one line, `pgup`/`pgdn` (or `ctrl+u`/`ctrl+d`) one window less one line, and `home`/`end` go to the top and the bottom.
- With another panel focused, `pgup`/`pgdn` still scroll the Description five lines; `home`, `end` and `f` do nothing.
- When not all of it fits, the title reads like `Description · 12–31 of 140` (wrapped screen lines), with `↓ more` while lines remain below.
- The focused Description gets more room: the rest of its column on wide terminals, and on stacked layouts it moves to the top until focus leaves.
- `enter` or `f` opens it full page. The scroll keys, `o` and `?` work there; `esc` or `f` returns with the Description focused and the panel scrolled as before.
- ard keeps only the first 16 KB of a body, and the page shows at most 2000 lines. A cut body ends with a line saying so; `o` opens the issue on GitHub.

### Related issues

The Related panel lists, in this order, what the issue is **blocked by**, what it is **blocking**, its **parent**, its **sub-issues** and its **PR**. Closed ones are dimmed, and a blocker shows its state and reason.

- `left`/`right` move focus between the panels (see [Reading the description](#reading-the-description)). The marker shows which of Jobs and Related has the cursor.
- `up`/`down` select a row. `enter` opens a same-repository issue on its own page, and opens a pull request or an issue of another repository in the browser.
- `esc` goes back one page, so after following a related issue `esc` returns to the issue you came from, then to the list.
- `loading…` shows while the panel reads GitHub. `related not loaded: <reason>` means the read failed, and `partly loaded: <reason>` means some rows are missing. Until the read finishes, or if it fails, the panel shows only the blockers and PR ard already knows. `No related issues.` means there are none.

`j` and `k` jump to the next or previous blocked issue, replacing the page without adding a back entry.

### Acting on the issue

| Key | Does |
| --- | --- |
| `a` | Approve a plan that waits for approval (adds `ard:approved`). |
| `t` | Retry a failed issue. |
| `h` | Hand the issue to a human (`ard:needs-human`), or release it. |
| `H` | Put the issue on hold (`ard:hold`), or release it. |
| `o` | Open the issue in the browser. |
| `O` | Open its pull request. With none, a toast says `#N has no pull request`. |

`a`, `t`, `h` and `H` ask `y/N` before touching GitHub; any key but `y` cancels. On a closed issue they refuse with the toast `#N is closed`.

If the browser cannot be started, a toast shows `could not open the browser: <url>`. Copy the URL from it.

## The job page

Press `enter` on a job in the jobs table. The **Job** panel shows the job id, `stage:role`, status and attempt, start, end and duration, cost, token counts, why it failed (when it did), its branch and its pull request. **Output files** lists the job's files:

| File | What it is |
| --- | --- |
| `close-out` | The report the agent wrote for the controller (`.ard/<issue#>/<stage>-<role>.md`). |
| `log` | The agent's output, redacted. |
| `prompt` | What the job was told: the role prompt and the user message. |
| `costs` | The job's cost record (`.ard/<issue#>/costs/<job id>.json`). |

`up`/`down` select a file and `enter` opens it in a read-only view. `esc` closes the file, and `esc` again returns to the issue page, with the same job still selected.

### Files that are not there

A file that is not available is dimmed with a note, and opening it shows the same note:

- **`not committed yet`**: the file is not on the issue's branch or the default branch yet. A job that is still running, or has just finished, has not committed its files. Check again after close-out.
- **`no redacted copy yet`** (the `log` only): there is no committed, redacted log for this job. The command center never reads a raw log of a finished job and never redacts one itself, so it waits for close-out to commit the redacted copy. This is not a bug. A log that still fails the secret scan is held back for good; see [Security](../security.md).

### A running job's log

Opening the `log` of a running job tails its output live, parsed into thinking, text and tool calls. The marker row reads `live · parsed`. Once the job finishes, the tail is dropped and the committed, redacted log loads (`finished · filtered log`).

| Key | Does |
| --- | --- |
| `v` | Cycle the log view: transcript (the default), parsed, raw. |
| `G` or `end` | Jump to the end and follow new output. |
| `s` | Toggle autoscroll. |
| `g` or `home` | Go to the top. |
| `up`/`down`, `pgup`/`pgdn`, `ctrl+u`/`ctrl+d` | Scroll by line or page. |
| `w` | Toggle line wrap. With wrap off, `left` and `right` scroll sideways. |
| `i` | Fold or unfold the prompt header at the top of the log. |

Scrolling up stops the follow; `G` resumes it. `waiting for output` shows until the agent has written something.

## Scanner page

Press `enter` on a scanner row in the dashboard's Next tick box to open its page. It has three boxes: Scanner (the facts: `Name`, `Every`, `Last run` with its outcome and commit, and `Spend`, plus the lines described under [Failing scanners](#failing-scanners) and [Held scanners](#held-scanners)), Runs, and Issues, followed by the scanner's run log (see [Scanner run logs](#scanner-run-logs)).

`n` runs the scanner now. It asks `Run scanner <name> now? [y/N]`, and on `y` forces the scanner to run on the next tick. In the log, `s` toggles autoscroll, `g` or `home` goes to the top, `G` or `end` to the end, and `up`/`down` scroll by line. `esc` returns to the dashboard.

## Failing scanners

When a scanner's runs end in `outcome=error`, its page adds three lines to the facts: `State` (`error · N consecutive failures`), `Last ok` (when it last succeeded, or `never succeeded` if no success is recorded) and `Error` (the first line of the last error). Other outcomes do not change the count. The lines disappear when the scanner next succeeds.

## Held scanners

A scanner that is at `max_open` (or the global `global_max_open`) skips its runs: it records a dropped run and does not scan. Its Next tick row shows `full` (or `cap`) in place of the last-run age, and its page adds three lines after `Spend`:

- `Held`: only while held. It gives the start of the current streak of skipped runs, how many runs were skipped, and the open count against the limit.
- `Filed`: issues the scanner created in the last 7 and 30 days, its open issues now, and the open findings on them. Runs recorded before the upgrade count as 0.
- `Backlog`: findings the newest scan found but could not file for lack of budget, with the time of that scan. It is never current: a held scanner does not scan, so findings that appeared after the scan are not counted. It reads `unknown` until a scan has recorded a value.

The two figures are shown separately because the backlog can be stale and can overlap the open issues. In the Runs box, a run that held findings back reads `filed 5 held 7`.

## Scanner run logs

A scanner's page (`enter` on a scanner row in the dashboard) has its own run log, with different notes. `withheld: not redacted` means the log exists but has not been marked redacted, and `log expired (7-day retention)` means the host-local copy is past its seven days. A withheld log is a redaction hold, not a fault. These notes belong to scanner runs, not to job pages.

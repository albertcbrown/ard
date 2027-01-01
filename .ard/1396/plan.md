# Plan for #1396

## Design

### Approach

This is the agent half of the operator service designed in `.ard/1388/plan.md`. The dock, event feed and persona are in the code, so this section replaces that design where the two differ. The operator is a service of `ard serve` with no label, pool slot, worktree or job row. It never gets the effect layer or a GitHub client. Ship session and sandbox together: the session must not run without the sandbox.

**Start conditions.** Command center shown, `ui.operator` on, `Resolved.Persona` set, executor local, and the repo default agent is `claude`. Otherwise no turn can run and the pane (or, headless, the log) says why.

**Config.** Add no keys. `model`, `timeout`, `max_budget_usd` and `budget_usd_per_day` come from `overrides: agents/main` (already loaded into `config.Persona`). Zero values default to the repo model, 5m, $1 and $10. `operator.wake` is already read.

**Host layout.** Base `<stateDir>/agents/main/`, so dry-run stays separate. Dirs 0700, files 0600.

| Path | Agent access | Holds |
|---|---|---|
| `data/` | cwd, read-only | `events.jsonl` (the feed writes it today), exported context |
| `data/.ard/agents/main/rules.md` | read | controller copy |
| `data/notes/notes.md` | read and write | the only writable file |
| `persona/prompt.txt` | none | `--append-system-prompt-file` |
| `claude/`, `home/` | none through tools | `CLAUDE_CONFIG_DIR` (kept between turns), empty HOME |
| `transcript.jsonl`, `archive/` | none | redacted history, old sessions |

Notes sit inside `data/` because the merged `prompt.txt` reads `notes/notes.md` and `.ard/agents/main/rules.md` relative to cwd. Copy both persona files from the same pinned config tree that role directories come from, never from the owner's checkout.

**Turns.** One `claude -p` per typed message or wake, one at a time, through one queue.
- New `agent.StageOperator`: Issue 0, Role `main`, `KeepSession` true, new `Spec.Message` (required, used for fresh and resumed runs). `Untrusted`, `OutputFile`, `ReadDirs` and `Network` are refused. `ResumeMessage` is not used.
- `Message` is the owner's typed text, or for a wake a fixed sentence holding only event ids, kinds and issue numbers. Event text is never in it.
- Keep the session id in meta `operator.session_id`. Start a new session, archiving the old one, when the CLI says the session does not exist (new `agent.Result.SessionMissing`), the session files exceed 5 MiB, or the sandbox mode changed. Retry that turn once. Other failures keep the id.
- Find how the pinned CLI reports a missing session by capturing it. Do not guess the text.
- Check whether `total_cost_usd` on a resumed run is per run or cumulative. If cumulative, record the difference.
- After each turn, including failed ones, redact `notes.md` through `os.Root` with the feed's cleaner. If flagged, move it to `archive/` and tell the owner. A flagged reply is withheld, not shown or stored.

**Sandbox (both modes).**
- Keep `--restricted`, `--safe-mode`, `--strict-mcp-config`, `--disable-slash-commands` and `--permission-mode=dontAsk`.
- `--tools=Read,Grep,Glob,Edit,Write`. No Bash, no MCP, no `--add-dir`.
- `--allowed-tools` holds path-scoped rules only: reads of `data/**`, and `Edit` and `Write` of the absolute `notes.md` path. Pass no bare `Read`, `Write` or `Edit`, which could allow any path. Check the rule syntax in the CLI docs.
- Build the env from scratch: PATH, HOME=`home/`, LANG, TMPDIR, the adapter's fixed values and one model credential. Check it with `executor.EnvPolicy` (`CheckEnv`, `CheckFixed`). Inherit nothing else.
- With `ARD_AGENT_IMAGE` set, use Docker with the jobs' hardening flags: `data` read-only, `data/notes` mounted read-write over it, `claude` read-write, prompt read-only, no worktree. Never fall back to host mode if Docker fails.
- The acceptance rests on the CLI denying reads outside cwd. The `integration` test runs the real adapter argv with the real CLI and a scripted model. It must show denial for the key file, `~/.config/gh`, the CLI config dir, `/proc/self/environ` (Linux), and a write or edit anywhere but `notes.md`. It must show the allowed read and write succeed. If the key file or `gh` read cannot be denied, stop and report it. Do not weaken the test.

**Exported context.** Refreshed before each turn, size-capped, redacted; a file that cannot be redacted is left out.
- `status.json`: running revision, origin/main SHA, merges since the last typed turn, open PRs, issues by state with blockers, warnings grouped by message.
- Issues and PRs from the mirror.
- Recent jobs and close-out plans from state.
- `plan.md` and committed job logs for open issues and recent failures, read as git objects from the controller clone.
- Log tails of failed jobs, and the `serve.log` tail.
- Open host files through `os.Root`, follow no symlinks, and never copy from a job worktree. Third-party text is marked untrusted.

**Wakes.** Act only on feed records with `Tier == operator.Wake`. Collect for 30s, merge by issue, at most one wake per minute. The global pause drops automatic wakes but not typed messages. Log the operator's own messages with `operator.LogPrefix` so they cannot wake it.

**Budget.** Do not add job rows. New table `operator_usage` (migration `0011`), one row per turn. Include it in `spendBetween`, `SpendPeriods` and `EarliestUsage` as stage `operator`, role `main`, so it counts in the repo cap and the header. New `budget.Gate` method, called before each turn and failing closed, checks the repo cap (with its override) and the operator daily cap. It returns the smaller of the per-turn cap and what is left. Unreported cost counts as $0, as for jobs. Also consult the existing limits book before a turn, and record the turn's usage windows and limit hit there. A refusal shows "operator paused: budget".

**UI.** `enter` now sends. `internal/ui` declares a small interface for send and updates, implemented in `servecmd`. Add replies and owner messages to the feed lines, history scrolling, turn state, cost and the config row. Wording and layout follow the `## UX` section. All agent text passes through `Clean`.

### Affected modules

- `internal/agent/agent.go`: new `StageOperator`, `Spec.Message`, `Result.SessionMissing`, validation.
- `internal/agent/claude`: `adapter.go` (operator argv), `prompt.go` (message), `parse.go` (missing session), `cli_integration_test.go` or a new `integration` test file (isolation).
- `internal/executor/local`: new `session.go`, a host and Docker runner with no worktree, with timeout and process-group kill.
- `internal/operator`: new turn queue, wake batching, session, notes, transcript and exporter files; update the package comment in `record.go`.
- `internal/state`: new `migrations/0011_operator_usage.sql`, new record method, `usage.go` queries.
- `internal/budget/budget.go`: new operator gate method.
- `internal/snapshot`: operator spend, cap and state.
- `internal/servecmd`: `operator.go`, `serve.go`, `ui.go`.
- `internal/ui`: `operator.go`, `opfeed.go`, `header.go`, `config.go`, `help.go`, goldens.
- `docs/proposal.md`, `docs/site` (`command-center.md`, `security.md`, `operations.md`, `configuration.md`, `troubleshooting.md`), `docs/layout.md`: remove the "placeholder" and "not yet run" statements.

### ADR
ADR needed: no. It carries out the design of #1388 and reverses no recorded decision; `docs/proposal.md` records it in the same pull request.
## UX

This is the `## UX` of `.ard/1388/plan.md`, narrowed to this slice. The dock, focus, zoom, paste, event lines, footer hint and off toast are built and stay as they are. The points below are what this slice adds or changes.

### Flows

**Send.** In the focused input, `enter` sends and does nothing on empty input. Focus stays and the input clears. The message shows at once as a `you` entry. Up to 3 messages queue behind a running turn; each shows `(queued)` until its turn starts. With the queue full, the input is kept and a toast shows. Typing `status` is an ordinary message; the persona's template shapes the reply (no UI special case). No new command line flags.

**History.**
- Entries are `HH:MM  you       text` and `HH:MM  operator  text`, in time order with the event lines. Owner and operator text is not dim; event lines stay dim and unchanged.
- Split a reply on newlines first, then `Clean` each line, because `Clean` turns newlines into spaces. Wrap with a hanging indent under the text.
- Lines from `--- draft ---` to `--- end draft ---`, markers included, have no indent, so they copy cleanly.
- `up`, `down`, `pgup` and `pgdown` scroll while focused or zoomed. The view follows the end; when scrolled up, the title row shows `↓ N new`.
- Keep the last 200 entries. The pane starts empty after a serve restart, as now; the session still remembers.

**Wakes.** No `you` entry. The title shows `diagnosing #N`, then one `operator` entry per wake, with one line per issue: issue, cause, log line, key to press. The wake `Message` is `Wake: diagnose events <id> (<kind>, #<issue>), ... from events.jsonl. Answer with one line per issue: cause, log line, key to press.`

**Recommendations.** Plain text naming an existing key and issue. Nothing is clickable or runs.

**Title row.** `-- operator · <state> · today $0.42/$10.00 · last $0.03 ---- : type  z zoom --`
- `today` is operator spend against the operator daily cap. `last` is the last turn's cost and is omitted before the first turn.
- Hints: unfocused `: type  z zoom`; focused `enter send  esc back`; zoomed and unfocused `: type  z restore` (effective keys).
- When narrow, drop in this order: `last`, the hints, the word `today`, the cap. The state and `↓ N new` stay longest.
- With `m.ascii`, `|` replaces `·` and `v` replaces `↓`.

**Collapsed (one line).** `operator · <state> · op $0.42 · 3 new`, with `: open  z zoom` at the right. `N new` counts replies and diagnoses not yet seen in the full pane, and is omitted at 0.

**Header.** `header2` adds `op $0.42` after the repo spend when the operator can run, including `op $0.00`. When narrow it drops after the `today` label, 7d and 5h, and before the clock zone. Operator spend is also inside the repo figure.

**Unavailable.** When a start condition fails, the pane keeps its size, focus and zoom, shows the reason in place of the history hint, and shows event lines as now. `enter` keeps the input and shows the same reason as a toast. No title state, `last` or header `op`.

**Failed turns.** On a failed, timed-out or budget-refused typed message, put it back in the input if the input is empty. Queued messages behind it still run, except under a budget refusal, where they are dropped and marked `(not sent)`.

### Messages

Title states: `idle`, `thinking 12s`, `thinking 12s · 2 queued`, `diagnosing #1342 8s` (first issue, plus ` +2` for more), `wakes paused` (global pause; typed messages still work), `paused: budget`, `error` (last turn failed; cleared by the next success).

Lines in the history (`operator` entries):
- `new session (previous archived)`, before the reply.
- `operator paused: budget (operator cap $10.00/day reached)`
- `operator paused: budget (repo daily cap reached)`
- `operator paused: budget (usage limit until 16:00)`
- `operator turn failed: <reason>. Press enter to send again.`
- `operator turn timed out after 5m. Press enter to send again.`
- `operator could not diagnose #1342: <reason>`
- `operator reply withheld: it looked like it held a secret`
- `notes.md looked like it held a secret; moved to <path under agents/main/archive>`

Rules for those lines:
- Use the configured cap and timeout values.
- A budget pause line appears once per pause for wakes, and on every refused typed message.
- If the input held other text, so the message was not put back, omit `Press enter to send again.`
- `<reason>` is one line, redacted, cleaned and cut to 200 characters. It includes Docker start failures.

Unavailable reasons (pane and toast):
- `operator unavailable: needs executor local`
- `operator unavailable: needs agent claude`
- No persona, as built: ``operator: run `ard init` to add the operator persona``. An empty `prompt.txt` is already a config load error, so it gets no message here.
- Headless serve, log only: `operator not started: no command center`

Queue full (toast): `operator is busy: wait for a reply`

Input placeholders and focused footer stay as built: `: to type`, `ask the operator (esc to leave)`, `typing to the operator  esc back  ctrl+c stop`.

Config screen, replacing `operator  on`: `  operator  on · model <model> · wakes on failure, needs_human · $10.00/day, $1.00/turn`. Show effective values. With an empty `operator.wake`, use `no automatic wakes`. When unavailable: `  operator  on · unavailable: <reason without the "operator unavailable: " prefix>`. `off` is unchanged.

Help, `Operator` section (`operatorHelp` in `internal/ui/help.go`):

```
  :              type to the operator (every key is text; ctrl+c still stops)
  z              zoom the operator pane / restore it
  enter          send the message (while typing)
  up/down        scroll the history, also pgup/pgdn (typing or zoomed)
  ctrl+u         clear the input (while typing)
  esc            leave the input; restore a zoomed pane
  It reads and recommends. It never changes GitHub.
```

`:` and `z` remain the `{operator_focus}` and `{operator_zoom}` tokens.

### Design files
none (the layout mock-up is `.ard/1388/design/operator-pane.md`; where it differs, this section wins)
## Docs

All changes ship in the same pull request as the code. Describe what is built, and link to one place for detail: sandbox in `security.md`, pane in `command-center.md`, keys of config in `configuration.md`.

### Docs to change
- `docs/site/command-center.md`
  - "The operator pane": drop the placeholder text. Cover: what it does (reads and recommends, never changes GitHub); start conditions and unavailable messages; `enter`, the 3-message queue, history scrolling, draft blocks; wakes, and that global pause stops wakes but not typed messages; title row states and costs; collapsed line; failed turns; history is empty after a restart while the session resumes; when a new session starts and that `notes.md` carries over.
  - "The header": row 2 gains `op $X`, which is also counted inside `today`.
  - "The config screen and help": the new `operator` row, and the Operator help section's added keys.
- `docs/site/security.md`: new operator bullets.
  - Both modes: tools are Read, Grep, Glob, Edit, Write; no Bash, no MCP, no GitHub token; the only writable file is `notes/notes.md`; environment built from scratch with one model credential.
  - `ARD_AGENT_IMAGE` set: Docker with the listed mounts, no fallback to host. Unset: runs on the host, and the read and write limits are enforced by the `claude` CLI, not by an OS sandbox.
  - Redaction of context files, replies and notes, and what happens to a flagged one.
  - The existing "Host jobs can reach more" and "Host mode and Docker" bullets are about job roles; say the operator differs (it has no Bash) so they are not read as covering it.
  - The isolation test: `go test -tags integration ./internal/agent/claude`, not part of `make test`, run before merge and on each CLI version bump. Name the test with `-run` once it exists.
- `docs/site/operations.md`
  - "Logs and state", event feed bullet: replace "nothing is woken" and "nothing acts on it yet" (the feed itself still makes no model call; `wake` records now start an operator turn). Add the `agents/main/` files: `data/`, `data/notes/notes.md`, `claude/`, `transcript.jsonl`, `archive/`, and which are safe to delete.
  - "Usage limits": operator spend counts in the repo `budget_usd_per_day` and against its own daily cap (default $10, $1 per turn); the usage limit also pauses it; an unreported cost counts as $0.
- `docs/site/configuration.md`
  - `operator.wake` row: remove "Nothing wakes an agent yet"; say the listed tiers start automatic wakes, and `[]` means none.
  - `ui.operator` row: `off` also means no operator runs.
  - "Overrides", `agents/main` paragraph: remove "not yet run"; give the effective defaults (repo model, 5m, $1 per turn, $10 per day). No new keys.
- `docs/site/troubleshooting.md`: one new entry for the operator: `operator unavailable: …`, `operator paused: budget (…)`, and `operator turn failed` or `timed out`, each with what to do.
- `docs/site/getting-started.md`, `docs/site/roles/index.md`: remove "not yet run"; say the operator runs in the command center (link to the pane section).
- `docs/site/kubernetes.md`: add to the command-center differences that there is no operator.
- `README.md`: the `agents/main/` tree comment drops "installed, not yet run".
- `docs/layout.md`: `internal/operator/` describes the feed plus the session, turns, wakes, notes and context export (drop "no agent, nothing wakes yet"); `internal/executor/local/` gains the worktree-less session runner; `internal/budget/` gains the operator gate.
- `docs/proposal.md`
  - `.ard/` contract: remove "not yet run"; in the config example, drop "placeholder dock" and say what `operator.wake` triggers.
  - `agents/main` overrides paragraph: effective defaults.
  - "Agent CLIs plug in through adapters": the operator stage is the exception to the common tool profile; give its flags, path rules, resumed session and message.
  - "Guardrails" Budgets: the `operator_usage` table, its gate and how it counts in the repo cap. Add the sandbox and its host-mode residual risk.
  - Replace the "operator pane (placeholder, #1393)" bullet with the built behaviour (service outside stages, pool and job table; session id and new-session rules; no headless or Kubernetes). In "Operator event feed", remove "nothing acts on the `wake` tier yet".

### Docs not changed
- `docs/site/keys.md`: no new or renamed actions, and the text about the focused input still holds.
- `docs/site/install.md`, `docs/site/index.md`: no operator statements to correct.
- `docs/TODO.md`: no operator entry found.
- `CLAUDE.md`, `.ard/PRODUCT.md`: owner-maintained; not edited by this change.
- `internal/roles` starter persona: already merged; no wording change needed for docs.

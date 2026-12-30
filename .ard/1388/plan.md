# Plan for #1388

## Design

### Approach

The operator is a UI-attached service of `ard serve`, not a fifth stage of the label machine. It takes no `config.Kind`, label, pool slot, worktree or job row. It reuses the claude adapter, resume, the env policy, redaction and the budget gate. It never gets the effect layer or a GitHub client. The snapshot fix it depends on (#1370) is already on main.

Build in this order, each step green and documented: P1 dock, P2 feed, P3 agent, then starter tree. If the issue is not split before the worker starts, all four go in one PR.

**When it runs.** Only when the command center is shown, `ui.operator` is on, the persona exists and `executor` is local. Headless and Kubernetes serve start no operator, and the pane or log says why.

**Persona.** `.ard/agents/main/{prompt.txt,rules.md}` is read from the origin/main config snapshot, like roles. It is repo-only and never comes from `roles_repo`. The controller copies `rules.md` into the data dir, and `prompt.txt` goes in as `--append-system-prompt-file`.

**Config (all new).**
- `ui.operator: on|off`, default on.
- `operator.wake`, default `[failure, needs_human]`; these are the only two values.
- `operator.budget_usd_per_day`, default 10.
- `operator.max_budget_usd` per turn, default 1.
- `operator.model`, default the repo default.
- There is no `overrides` entry for the operator.

**Host layout.** The base is `<state.Dir(...)>/agents/main/`, so dry-run stays separate. This replaces the issue's `~/.ard/<owner>/<repo>/` path.

| Path | Agent access | Holds |
|---|---|---|
| `data/` | cwd, read-only | exported context, `events.jsonl`, `rules.md` |
| `notes/` | added dir, write `notes.md` only | `notes.md` |
| `claude/` | none through tools | `CLAUDE_CONFIG_DIR`, the CLI session |
| `home/` | none through tools | empty HOME |
| `transcript.jsonl`, `archive/` | none | pane history, redacted |

Paths stay stable across turns, because the CLI session is tied to cwd and config dir. No `requests/` directory in v1; it belongs to #1389.

**Turns.** One `claude -p` per user message or wake, one at a time, through a single queue with a 5 minute timeout.
- `StageOperator` requires Issue 0, Role `main`, `KeepSession` and a new `Spec.Message`. It forbids `Untrusted`, `OutputFile` and `Network`-driven options. `Message` is the user message for both fresh and resumed runs.
- `Message` is the owner's typed text, or for a wake a fixed sentence holding only event ids, kinds and issue numbers. Event text is never in it (invariant 6).
- Store `Result.SessionID` in meta `operator.session_id` after each turn.
- Reset the session once, and archive the old one, when the CLI reports that the session does not exist or the session files exceed 5 MiB. Other failures (limit, network, budget) keep the id. A fresh session's persona reads `rules.md` and `notes/notes.md` first.
- After each turn the controller redacts `notes.md` in place through `os.Root`, and redacts pane text before storing it.

**Isolation.**
- Tools are `Read,Grep,Glob` plus `Edit` and `Write` rules scoped to the absolute path of `notes.md`. There is no Bash and no MCP.
- Keep `--restricted`, `--safe-mode` and `--permission-mode=dontAsk`. `--restricted` confines the file tools to cwd and `--add-dir`, which is what denies the private key and `~/.config/gh` on the host. Do not add any other `ReadDirs`.
- Check the path-rule syntax against the CLI docs, and pin both the read denial and the write denial in `integration` tests.
- The env is built from scratch with one model credential, checked by `executor.EnvPolicy`.
- With `ARD_AGENT_IMAGE` set, run in Docker with the same hardening flags as jobs: `data` read-only, `notes` and `claude` read-write, at fixed container paths. A changed mode starts a new session.
- The exporter runs as the controller and must not be tricked into copying secrets. Read committed `.ard/<n>/` files as git objects from the clone. Open host files with `os.Root`, never following symlinks, and never copy from a job worktree.

**Exported context.** Refreshed before each turn, size-capped, redacted:
- `status.json`: running revision, origin/main SHA, merges since the last user turn, open PRs, issues by state with blockers, warnings grouped by message.
- Issues and PRs from the mirror.
- Recent jobs and close-out plans from state.
- `.ard/<n>/plan.md` and committed job logs for open issues and recent failures.
- A tail of failed jobs' logs.
- A redacted `serve.log` tail.

Issue, PR, plan and log files are marked untrusted, and the persona says so.

**Feed.** Three sources merge into one record type:
- `state.events` after meta `operator.events_cursor`. On first start, set the cursor to the current maximum id so history is not replayed.
- `mirror.Subscribe`, whose callback only sends to a buffered channel and never blocks.
- `snapshot.Ring` warn and error records, tracked by a new in-memory `Seq`. Drop `operator.*` messages so the operator cannot wake itself.

Every record is redacted (the Ring is created with no redactor), passed through the close-out ref and mention neutralising, and appended to `data/events.jsonl` with `"untrusted":true`. A record that cannot be redacted is dropped. The file is rotated by size. The pane batches the lines.

**Wake rules.** `failure` is a `state.EventFailure`; `needs_human` is `ard:needs-human` added to a mirror item. Collect for 30 s, merge by issue, and run at most one wake per minute. Retries, ticks and usage-limit events never wake. A global pause stops wakes but not the owner's own messages.

**Budget.** `jobs.stage` has a CHECK constraint, so do not add operator job rows. Add a new table `operator_usage` in migration `0011` and include it in `spendBetween` and `SpendPeriods`, as stage `operator`, role `main`. That puts it in the repo daily cap and the header. A new `budget.Gate` method checks the repo cap and the operator cap before each turn and fails closed. The turn's `--max-budget-usd` is the smaller of the per-turn cap and what remains. A subscription limit also pauses the operator: consult the limits book before a turn and record the turn's readings and limit hit. Either case shows "operator paused: budget" and leaves the pool alone.

**UI.** On resize or zoom, keep the terminal height in a new field and set `m.height` to what is left above the dock. Existing renderers and scroll maths then work unchanged.
- The dock is `max(8, 30%)` rows. Below 20 terminal rows it collapses to one line. Zoomed, it takes the whole height.
- Global actions: `operator_zoom` on `z`, `operator_focus` on `:`.
- Focused input is checked in `handleKey` right after `ctrl+c`, takes keys and paste, and leaves on `esc`. Add its literals to `literalAllow`.
- All agent and event text goes through `Clean`.
- The UI talks to the operator through a small interface declared in `internal/ui`.

**Fifth tree.** `agents` is added to the source paths, embed list, init path guard, init planning, starter drift and the starter `protected_paths`. Starter drift must treat `agents/main` as enabled.

### Affected modules

P1, dock:
- `internal/ui`: `model.go`, `view.go`, `keys.go`, `header.go`, `help.go`, footer, new `operator.go`, goldens and `checkFrame` cases at 80x24, 120x40, 160x40 and a short size.
- `internal/keymap/keymap.go`: the two actions.
- `internal/config` (`raw.go`, `types.go`, `defaults.go`, `keys.go`, `render.go`): `ui.operator` and the `operator` block.

P2, feed:
- `internal/operator` (new): feed, wake batching, exporter.
- `internal/state/events.go`: new `EventFilter.AfterID` and a max-id read.
- `internal/snapshot/events.go`: new `Event.Seq`.
- `internal/servecmd`: new `operator.go`, wired in `serve.go` and `ui.go`.

P3, agent:
- `internal/agent/agent.go`: new `StageOperator`, `Spec.Message`, validation.
- `internal/agent/claude/adapter.go`: operator argv and message; detection of a missing session.
- `internal/executor/local`: new `session.go`, a runner with no worktree for host and Docker that reuses the env and `docker run` construction.
- `internal/operator`: turn queue, session, notes, transcript.
- `internal/state`: new `migrations/0011_operator_usage.sql`, record method, spend queries.
- `internal/budget/budget.go`: new operator gate method.
- `internal/snapshot`: operator spend, cap and state.
- `internal/config` (`source.go`, `discover.go`): load `.ard/agents/main` into a new `Resolved.Operator`; exclude it from `SharedSourcePaths`.

Starter tree:
- `internal/roles`: new `agents/main/prompt.txt` and `rules.md` (conservative), `roles.go` embed, `config.yaml` adds `.ard/agents/` to `protected_paths`.
- `internal/committer/init.go`: `initPathRe` accepts `agents/<name>/`.
- `internal/initcmd` (`plan.go`, `detect.go`, `upgrade.go`) and `internal/starterdrift/drift.go`.

Docs, with each step:
- `docs/proposal.md`: command center, agents and roles, side effects, budget.
- `docs/site`: `command-center.md`, `keys.md`, `configuration.md`, the operations page.
- `docs/layout.md`: `internal/operator`.

Do not edit this repository's `.ard/` config or add `.ard/agents/`; a maintainer does that.

### ADR
ADR needed: no. It adds to the design without reversing a recorded decision, and `docs/proposal.md` records it in the same pull request.

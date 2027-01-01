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

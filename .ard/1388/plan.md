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
## UX

### Flows

**Layout.** The screen renders as today in the rows above, footer included, and the pane sits under it at full width.
- Pane height is `max(8, 30% of rows)`: a title row, history, and an input row. Below 20 rows it is one line. Below `minHeight` or `minWidth` there is no pane.
- No side borders. The title row is a rule. Use ASCII separators when `m.ascii`.
- The `?` help overlay takes the full height and hides the pane. Every other screen, the config screen and dialogs included, keeps it.

**Focus** (`:`, `operator_focus`).
- Every key and paste goes to the input. Only `esc` and `ctrl+c` leave.
- `enter` sends, and does nothing on empty input. `left`, `right`, `home`, `end`, `backspace` and `delete` edit. `ctrl+u` clears. `up`, `down`, `pgup` and `pgdown` scroll history.
- Pasted newlines and tabs become spaces. Input is one row that scrolls sideways, capped at 4000 characters.
- Focus stays after sending. Up to 3 messages queue behind a running turn.
- `esc` unfocuses and also restores a zoomed pane. Unsent text is kept.
- On a collapsed pane, `:` zooms and focuses.

**Zoom** (`z`, `operator_zoom`).
- The pane takes the whole height. `z` or `esc` restores it, and focus is not changed.
- While zoomed and unfocused, only `z`, `esc`, `:`, `?`, `q`, `r`/`ctrl+l`, `ctrl+c` and the scroll keys above act. Keys never act on the hidden screen, so `a` or `t` cannot change an issue unseen.
- A pending y/N prompt, search input or log filter input takes `:` and `z` as it takes any key today.
- Both actions use the key map, so remaps show in all hints and help.

**History.**
- Each entry is `HH:MM` (display zone), then `you`, `operator` or an event. Text wraps with a hanging indent.
- Events are dim. Events for one issue within 30 s join into one line. Operator and owner text is not dim.
- A wake diagnosis is one `operator` entry naming the issue, the cause, the log line and the key to press.
- The view follows the end. Scrolled up, the title row shows `↓ N new`.

**Cost.**
- The title row shows state, `today $X/$CAP` and `last $Y` (the last turn). It is visible on every screen.
- `header2` adds `op $X` after the repo spend. When narrow, it drops after the `today` label, 7d and 5h, and before the clock zone.

**Footer hint.** Right-aligned on every screen's footer: `: operator  z zoom`. The screen's own hints are cut first to make room. y/N prompts and toasts keep the whole footer.

**Recommendations.** The operator names the existing key and issue (`Press a on #1342`). A draft issue or `rules.md` change appears as plain text with no hanging indent, between `--- draft ---` and `--- end draft ---`, so it can be selected and copied.

**Status.** Typing `status` gets at most about 10 lines, in the order shown in the mock-up. Empty groups read `none`. The persona prompt carries this template.

**Off and unavailable.**
- `ui.operator: off`: no pane, header spend, footer hint or help rows. `:` and `z` show the "off" toast.
- No persona: a one-line hint instead of the pane. `:` and `z` show it as a toast and neither focuses nor zooms. `U` in the hint is the effective `starter_update` key.

**Config screen.** Add one `operator` row (see Messages).

### Messages

Title row states, after `operator · `:
- `idle`
- `thinking 12s`
- `diagnosing #1342 8s`
- `thinking 12s · 2 queued`
- `wakes paused` (global pause; typing still works)
- `paused: budget`
- `error`

Lines in the history or pane:
- Session reset: `new session (previous archived)`
- Operator cap: `operator paused: budget (operator cap $10.00/day reached)`
- Repo cap: `operator paused: budget (repo daily cap reached)`
- Subscription limit: `operator paused: budget (usage limit until 16:00)`
- Turn failed: `operator turn failed: <reason>. Press enter to send again.`
- Timeout: `operator turn timed out after 5m. Press enter to send again.`
- Wake failed: `operator could not diagnose #1342: <reason>`
- Queue full (toast): `operator is busy: wait for a reply`

On a failed, timed-out or budget-refused typed turn, the message goes back into the input if the input is empty. Events keep appearing while paused. `<reason>` is one line, redacted and passed through `Clean`.

Input placeholder:
- unfocused: `: to type`
- focused and empty: `ask the operator (esc to leave)`

Title row hints:
- unfocused: `: type  z zoom`
- focused: `enter send  esc back`
- zoomed and unfocused: `: type  z restore`

One-line states:
- Collapsed: `operator · <state> · op $0.42 · 3 new` with `: open  z zoom` at the right
- No persona: ``operator: run `ard init` (or `U`) to add the operator persona``
- Not local: `operator unavailable: needs executor local`
- Empty persona: `operator unavailable: .ard/agents/main/prompt.txt is empty`
- Headless serve (log): `operator not started: no command center`
- Off (toast): `operator is off (ui.operator: off)`

Config screen row: `operator  on · model <model> · wakes on failure, needs_human · $10.00/day, $1.00/turn`

Help, a section titled `Operator`, placed directly under each page's intro so it is not cut off:

```
  :              type to the operator (every key is text; esc leaves)
  z              zoom the operator pane / restore it
  focused        enter send, up/down/pgup/pgdn history, ctrl+u clear
  It reads and recommends. It never changes GitHub.
```

`:` and `z` are the `{operator_focus}` and `{operator_zoom}` tokens. Key map descriptions: `type to the operator` and `zoom or restore the operator pane`.

### Design files
- `.ard/1388/design/operator-pane.md`
## Docs

Each PR documents only what it ships (P1 dock, P2 feed, P3 agent, starter tree). If it is all one PR, make every change below. Follow the wording in `## Design` and `## UX`; where the built code differs, document the code. `internal/docscheck` requires `configuration.md` to match `config.Keys()` and `keys.md` to match the key registry.

### Docs to change

- `docs/site/command-center.md`:
  - New "The operator pane" section: it reads and recommends and never acts; dock size, one-line collapse, hidden under help; focus (`:`) and input keys; zoom (`z`) and which keys act while zoomed; event lines and which events wake it; status reply; draft blocks, including `rules.md` changes the owner applies by hand or through a PR; persona files `.ard/agents/main/{prompt.txt,rules.md}`; `notes.md`, session resume and "new session (previous archived)"; cost, caps and pause states; first run, `ui.operator: off`, and no operator on headless or `executor: k8s` serve.
  - "The header": add `op $X`.
  - "The config screen and help": add the `operator` row and the Operator help section.
- `docs/site/keys.md`: add `operator_focus` (`:`) and `operator_zoom` (`z`) to "All actions". Under the unmapped-keys text, say that in the focused operator input every key is text and only `esc` and `ctrl+c` leave.
- `docs/site/configuration.md`:
  - Table rows, key in backticks in the first column: `ui.operator` (`on`), `operator.wake` (`[failure, needs_human]`, the only two values), `operator.budget_usd_per_day` (`10`), `operator.max_budget_usd` (`1`, per turn), `operator.model` (repo default). State that there is no `overrides` entry and that the operator spend also counts against `budget_usd_per_day`.
  - "Merge gate": add `.ard/agents/` to the list `ard init` writes, and tell existing repositories to add it by hand.
  - `ARD_AGENT_IMAGE` row: the operator runs in this image when it is set.
  - `roles_repo` row: `agents/` is never loaded from the shared repository.
- `docs/site/security.md`: new operator bullet. No GitHub token, no Bash, no MCP; writes only `notes.md`; events and exported files are untrusted data, redacted; on the host, denial of reads such as the private key file and `~/.config/gh` rests on the claude CLI's restricted mode, not an OS sandbox; with `ARD_AGENT_IMAGE` it runs in Docker. Qualify the "Host jobs can reach more" bullet so it is clearly about jobs, not the operator.
- `docs/site/operations.md`:
  - "Kill switch": a pause stops automatic wakes, not typed messages.
  - "Logs and state": the operator directory `<state dir>/agents/main/` (name the real path), what each part holds, the redaction, the 5 MiB session reset, and that dry-run uses its own copy.
  - "Usage limits": the operator's daily and per-turn caps and the subscription limit pause only the operator; its spend is in the repo cap and header, not in any issue's cost table.
  - "Upgrades": `ard init` and `U` now also cover `.ard/agents/main/`; an edited `rules.md` or `prompt.txt` is left alone unless the owner chooses to replace it.
- `docs/site/troubleshooting.md`: one entry for the pane's messages and fixes: no persona, empty `prompt.txt`, needs executor local, paused: budget, turn failed or timed out.
- `docs/site/roles/index.md`: add `.ard/agents/main/` as the operator persona. Say it is not a pipeline role: no labels, job slot or role file, so "The four kinds" stays four.
- `docs/site/getting-started.md`, step 2: `ard init` also writes `.ard/agents/main/`.
- `docs/site/kubernetes.md`, "Not supported yet": the operator pane.
- `docs/proposal.md`:
  - "The .ard/ contract" and the "Configuration" tree: add `agents/main/`, human-owned.
  - Configuration YAML: `ui.operator`, the `operator` block, `.ard/agents/` in `protected_paths`; "Shared roles" excludes `agents/`; the `ard init` paragraph lists the persona.
  - "Key map actions": the two new global actions.
  - New command center paragraph for the operator: the service outside the label stages and pool, turns and resume, the `StageOperator` rules, host and Docker isolation, host layout, feed and wake rules, `operator_usage` budget.
  - "Guardrails": operator isolation, untrusted events and exports, the operator cap, and `.ard/agents/` among the human-owned files.
- `docs/layout.md`: new `internal/operator` line; add `agents/main` to the `internal/roles` line and the session runner to the `internal/executor/local` line.
- `README.md`: add `agents/main/` to the `.ard/` tree and one sentence on the operator pane where the command center is mentioned.

### Docs not changed

- `CLAUDE.md`: a protected path, and the worker does not need to edit it. Its invariants still hold.
- `.ard/PRODUCT.md`, `.ard/config.yaml`, `.ard/agents/`: human-owned; a maintainer adds the persona and the protected path.
- `docs/site/index.md`, `install.md`, `labels.md`: no change to the loop, installation or labels.
- `docs/site/command-center/issue-and-job-pages.md`: page content is unchanged.
- `docs/site/roles/{scanners,triage,workers,reviewers}.md`: the operator is none of these.
- `docs/TODO.md` (generated), `docs/runbooks/`: not affected.
- `mkdocs.yml`: no new page.

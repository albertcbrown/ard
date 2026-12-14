# Plan for #952

## Implementation

### Steps

Single file edit: `docs/site/operations.md` (existing). Keep the house style (short sections, bullet lists, operator voice, `#NNN` refs only where the page already uses them). Each claim below was checked against the code; the worker must re-check against what is on main when it runs (issues 959 and 963 may have merged and change the loop list or keys).

1. **Running and stopping** (`## Running and stopping`): replace the `--loops` sentence's implied short list by the full names. Source: `knownLoops` in `internal/servecmd/serve.go:115` (test `TestKnownLoopsMatchLoopNames` in `internal/servecmd/loops_test.go`): `scanners, stale, triage, workers, reviewers, reviewfix, merger, prwatch, janitor, reaper, budget, limits, digest, approvals, issues`. An unknown name exits with code 2 and lists the known names. Default is every loop. `budget` is the status-issue notice loop; the claim gate is always on whatever `--loops` says. Give a one-line meaning per loop only where the proposal states it (`docs/proposal.md` kill switch and Observability paragraphs: `budget`/`limits` notice loops, `issues` read-only loop for the command center issue list, `digest` daily digest). Do not invent meanings for `prwatch` and `approvals`; list them by name. NOTE: the CLI help (`internal/cli/cmd_serve.go:66`) and the proposal's `--loops` sentence (~line 318) list only 9-10 names: they are out of date and the code wins. Say so in the PR. Also add a link to the command center page's keys where `p` and `+`/`-` are mentioned (existing link `command-center.md` is already on the page).
2. **Kill switch** (`## Kill switch`): replace "Any one of these" list with the four sources the code checks (`controller.NewPauseGate`, `PauseFilePath`, `docs/proposal.md` Kill switch bullet ~line 597):
   - the local pause file `~/.ard/pause/<owner>/<repo>` (owner and repo lowercased; `ard serve` creates the directory; `touch` pauses, `rm` resumes; anything at the path pauses, content ignored);
   - `paused: true` in the `config.yaml` in the host's working tree (only that key is read locally);
   - the `ard:pause` label on the status issue;
   - `paused: true` in `config.yaml` on `origin/main` (already listed).
   Add: the `p` key in the command center creates the pause file, and when that file is the pause in force removes it after a confirm; it never lifts the label or config sources (`internal/servecmd/controls.go` `Pause`/`Unpause`; proposal ~597). Add: the pause file and local `paused` cannot be lifted from GitHub. Add: it fails closed: an unreadable status issue, failed fetch of `origin/main`, or a config that fails to load counts as paused, and if the config cannot load at startup `ard serve` starts paused, tells the status issue and retries every tick (`internal/servecmd/serve.go:329-335`). Keep "the costs loop keeps running while paused"; add that the Reaper, budget, limits and issues loops also keep running (proposal ~597). Also add a low-disk subsection pointer here or its own section (step 5).
3. **Logs** (`## Logs and state`): "The controller logs to stderr" is true only with `--no-ui` (or when stdout/stdin is not a terminal, or `TERM=dumb`). With the command center, logs go to `~/.ard/logs/<owner>/<repo>/serve.log` (mode 0600, rotated to `serve.log.1` at 10 MiB; `internal/servecmd/uilog.go`, `serve.go:185-208`); the path is shown on the config screen and printed on quit. Audit claim is correct; `command-center.md:17` already says the same, so link to it. Add `~/.ard/logs/` and `~/.ard/locks/` to the State directory bullet.
4. **Job slots** (new `## Job slots` section, after "Usage limits" or before it): `+`/`-` (also `=`/`_`) in the command center add or remove one worker slot at run time (`internal/keymap/keymap.go:85-86`, `internal/servecmd/slots.go`, `controls.go`). It overrides `max_pods` in memory only, clamped to 1 .. min(2 x `max_pods`, 16); `.ard/config.yaml` is never written; the override clears when `max_pods` on `origin/main` changes, and on restart. Lowering below running jobs drains (command center shows `draining`; proposal ~599). Works under `--dry-run`. Do not document #963's budget-cap keys unless merged.
5. **Leader lock and low disk** (new sections `## One controller per repository` and `## Low disk`):
   - Leader lock: a second `ard serve` for the same repo exits with an error naming the holder (pid, host, start time); `flock` on `~/.ard/locks/<owner>/<repo>.lock`, local filesystem only, shared by live and dry-run (`internal/controller/lock_unix.go`, `serve.go:178`). Unix only.
   - Low disk: the pool stops starting jobs when free space on `~/.ard` (and the clone, except under executor k8s) falls below 2 GiB and starts again above 3 GiB (`internal/hoststat/diskgate.go:13-15`, `internal/servecmd/disknotice.go`); running jobs continue; ard posts one status-issue comment when the episode starts and one when it ends. Audit item "low-disk pause" is confirmed. Do not say it uses the kill switch: it is a separate pool gate.
6. **Daily digest** (new `## The daily digest`, near "The cost table"): the `digest` loop posts one status-issue comment per day titled "daily digest for <date> (<zone>)" covering the previous full day in the display time zone: open issues per `ard:` label, jobs run, failures with a per-role split, spend; a restart does not repost (`internal/digest/digest.go`, proposal ~599). Link `configuration.md` display timezone (`display.timezone`, `ARD_TIMEZONE`, configuration.md:156). The loop checks every 10 minutes and is skipped by `--loops` selections that omit `digest`.
7. **`ard labels sync`** (new short section "Labels", or under "The status issue"): `ard labels sync` creates or updates the `ard:` labels on the repository; it is the labels-only part of `ard setup` (`internal/cli/cmd_labels.go`). Check `docs/site/getting-started.md` for how `ard setup` is described and link to it. Before writing, run `go run ./cmd/ard labels sync --help` (or grep the handler) to confirm the handler is wired (the command returns "not implemented" if `Handlers.LabelsSync` is nil); if not wired, do not document it and say so in the PR.
8. `mkdocs.yml`: no change expected (command-center.md is already in `nav:` at line 34 and linked from operations.md). No new pages. Run `mkdocs build --strict` if mkdocs is installed (`docs/site/requirements.txt`).

### Network inputs

None.

### Test plan

Docs only; no Go tests. Checks:
- `mkdocs build --strict` (if available): no broken links, nav intact.
- Every relative link in operations.md resolves (`command-center.md`, `configuration.md`, `getting-started.md`, `operations/gate-2-runbook.md`).
- Re-grep `knownLoops` and `internal/keymap/keymap.go` just before finishing, so the page matches main, and note in the PR where the audit or the proposal disagreed with the code (the `--loops` list is the known case).
- `git diff --stat` shows only `docs/site/operations.md`.

### Risk

Low. Docs only. No protected paths touched. The main risk is wording drifting from code that issues 959 (loop list) and 963 (new keys) may change; the worker re-checks on main.

### Size

S to M (roughly 80-120 added lines). Files: `docs/site/operations.md`.

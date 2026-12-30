# Plan for #1416

## Design

### Approach

**Fix the starter Dockerfile first.** `ARG AGENT_IMAGE` in `internal/roles/reviewers/security-review/Dockerfile` is declared inside the `tools` stage. A later `FROM ${AGENT_IMAGE}` is then blank even with `--build-arg` (reproduced with Docker 29.10.1 on a minimal Dockerfile). So setting `ARD_AGENT_IMAGE` alone does not make the starter build, on Docker or in the cluster builder. Move the `ARG` above the first `FROM`, with no default, and delete the in-stage one.

**Detect at load, in `internal/config`.** Discovery reads the role's Dockerfile and sets `Role.NeedsAgentImage` when any `FROM` image token uses `$AGENT_IMAGE` or `${AGENT_IMAGE}`. A form with a fallback (`${AGENT_IMAGE:-x}`) does not count, and neither does a global `ARG` default on the plain form. The parser skips comments, joins continued lines, ignores `FROM` flags such as `--platform`, and matches `FROM` in any case.

**One rule, applied by the callers that know the host.** A role is unrunnable when `Executor != "k8s"`, no agent image is set and `NeedsAgentImage` is true. Kubernetes needs no check: with role image builds on, `kube.New` defaults `AgentBase`; with them off, the Dockerfile is ignored.

- `ard config check`: one `config.Error` per role (file = the Dockerfile), so it exits non-zero. It names the role and the fix: set `ARD_AGENT_IMAGE`, or remove the role directory. Do not offer `when:` as a fix for this: a role with `when:` still fails on every PR that matches, and the rule skips it all the same.
- `ard serve`: not a load error, because that pauses everything. `cfgLoader.Load` returns a copy of the config with those roles moved from `Roles` to `Skipped`. Every loop, the ready gate, the merger and reviewer selection then treat them like absent roles, so nothing is claimed and no new review is requested.
  - Never mutate the `*Resolved` from `src.Load`. Reuse the same copy while the input pointer is unchanged.
  - Pass the unfiltered config to `drift.Observe`, so a skipped role is not classified as missing or disabled.
  - Log `role.skipped` with `kind`, `role` and `reason=agent_image_required`, once per role per process.
  - The command center reads `cfg.Skipped` through the snapshot and shows one warning per role.
- `ard init` and the `U` dialog: list the proposed (created, updated or replaced) roles that are unrunnable, using `ARD_AGENT_IMAGE` from the CLI env for `ard init` and `wiring.AgentImage` for the dialog. Also put the line in the `ard init` PR body.

**No self-contained base image.** The review agent needs the agent CLI from the agent image; a second image to pin belongs to #55.

### Affected modules

- `internal/roles/reviewers/security-review/Dockerfile`: global `ARG AGENT_IMAGE`.
- `internal/config/dockerfile.go` (new): the `FROM` parser.
- `internal/config/discover.go` (`inspectRole`): set the flag.
- `internal/config/types.go`: `Role.NeedsAgentImage` (new), `Resolved.Skipped` (new), and methods (new) that list the unrunnable roles and return the filtered copy.
- `internal/configcmd/config.go` (`Check`): report the problems.
- `internal/servecmd/cfgloader.go` (`cfgLoader.Load`): filter, log once.
- `internal/snapshot/config.go` or `snapshot.go`, `internal/ui/config.go` and the dashboard notices: the warning (new field).
- `internal/initcmd/initcmd.go`, `body.go`, `upgrade.go` (`Preview`, `UpgradeDeps`): the requirement (new fields).
- `internal/servecmd/starterupdate.go` (`deps`, `toUIPreview`), `internal/ui/starter.go` (`StarterPreview`, `renderStarterDialog`): show it.
- `docs/proposal.md` (Executors and the Reaper; the `.ard/` Dockerfile bullet under Configuration), `docs/site/configuration.md`, `docs/site/troubleshooting.md`.
- No change to `internal/executor/local` or `internal/executor/kube`.

Tests:

- Parser table test.
- Config check reports the problem; with the image set it does not; k8s does not.
- `cfgLoader` moves the role to `Skipped`, and a reviewer tick claims no job and adds no `ard:executor:failed`.
- Every starter Dockerfile declares each variable used in a `FROM` before the first `FROM`.
- Run the integration test in `internal/roles/security_review_aid_integration_test.go` if Docker allows, with `ARD_AGENT_IMAGE` in the form users set it (a local image ID). If `FROM` rejects that form, report it.
- Existing `configcmd` tests that load the full starter need an agent image set.

### ADR

ADR needed: no, this adds a config check and a skip rule and reverses no recorded decision; record it in docs/proposal.md.
## UX

### Flows

No new keys, flags or commands. A "skipped role" below is one the Design section calls unrunnable: not on executor `k8s`, no agent image set, and its Dockerfile needs one. `<dir>` is the plural kind (`reviewers`, `scanners`, `triage`, `workers`) and `<name>` the role name.

- **`ard config check`**: one problem line per skipped role on stderr, and a non-zero exit. With `ARD_AGENT_IMAGE` set in the command's environment, or on `k8s`, there is no line.
- **`ard serve`**: starts and runs, not paused. It logs `role.skipped` at WARN once per role. Nothing is posted on issues or PRs, and no label is added.
- **Command center, dashboard**: one warning line per skipped role at the top of the Tick box, above the `! scanner … failing` line, styled like it (`warnStyle`, `Trunc`, `Clean`). Show every skipped role, sorted by kind then name. It goes when the reloaded config no longer skips the role.
- **Command center, config screen**: a WARNING block in the "Executor" section, after the host warning when there is one. Absent when nothing is skipped.
- **`ard init`**: one line per affected proposed (create, update or replace) role on stdout, after the file list and left-alone lines and before the `opened PR` / `dry-run: would open` line. Exit status is unchanged. Also printed under `--dry-run`.
- **`ard init` PR body** (also the `U` PR): a `## Needs an agent image` section after `## Files`, and after `## Detected` when present. Omitted when no role is affected.
- **`U` dialog**: the lines sit directly under the title, before the file sections, so a short terminal does not cut them off. Style `warnStyle`. They do not change the keys or the confirm step. Not shown while loading, on error, when `ard-init` already exists, or in the diff view.

### Messages

Config check problem (a `config.Error` with `File` set to the role's Dockerfile, no `Key`):

    .ard/<dir>/<name>/Dockerfile: needs an agent image (FROM uses AGENT_IMAGE), but ARD_AGENT_IMAGE is not set; set it, or remove .ard/<dir>/<name>/

Serve log (WARN). `kind`, `role` and `reason` are as in the Design section; `hint` is added:

    role.skipped kind=<kind> role=<name> reason=agent_image_required hint="set ARD_AGENT_IMAGE and restart ard serve"

Dashboard, Tick box:

    ! <name> skipped: needs ARD_AGENT_IMAGE

Config screen, Executor section (first line in `warnStyle`):

      WARNING: <dir>/<name> is skipped: its Dockerfile needs an agent image
      fix: set ARD_AGENT_IMAGE and restart ard serve, or remove the role

For a reviewer, add this line between the two:

      pull requests get no review from it

`ard init` stdout:

    note: <dir>/<name> needs ARD_AGENT_IMAGE; ard serve skips it until that is set

PR body (no claim about the operator's environment beyond the condition):

    ## Needs an agent image

    These roles build on the agent image. On the `local` executor, `ard serve` skips them until `ARD_AGENT_IMAGE` is set:

    - `<dir>/<name>`

`U` dialog, one row per role:

    <dir>/<name> needs ARD_AGENT_IMAGE: skipped until set

None of these messages mentions `#55` or any other ard issue number: in another repository it would link to an unrelated issue.

`docs/site/troubleshooting.md` gets the heading `## A role is skipped: agent_image_required`, quoting the config check line and the dashboard line.

### Design files

none
## Docs

A role is "skipped" here when it is not on executor `k8s`, no agent image is set and its Dockerfile's `FROM` uses `AGENT_IMAGE`. Quote messages exactly as the UX section gives them. In docs, do not say a `when:` rule avoids the skip.

### Docs to change
- `docs/proposal.md`:
  - "Executors and the Reaper", at "Default agent image under the local executor": such a role is detected at config load. `ard config check` reports it and exits non-zero. `ard serve` does not pause: it leaves the role out, claims no job, requests no new review from it, and logs `role.skipped reason=agent_image_required` once per role per process. `executor: k8s` is unaffected. A skipped reviewer means pull requests get no review from it.
  - Same section, correct "Unset keeps today's behaviour" so it excepts these roles.
  - The `.ard/` Dockerfile bullet: `ARG AGENT_IMAGE` must be declared before the first `FROM`. Remove "otherwise the default `ard-agent:dev` stands": the starter declares no default. A `FROM` that uses the variable requires a configured agent image, even if a global `ARG` gives it a default; only a form with a fallback (`${AGENT_IMAGE:-x}`) does not.
  - The security reviewer paragraph ("The starter security reviewer"): it needs `ARD_AGENT_IMAGE` on the `local` executor and is skipped without it.
  - The `ard init` paragraph and its command center update: `ard init`, its PR body and the `U` dialog name proposed roles that will be skipped.
- `docs/site/configuration.md`:
  - `ARD_AGENT_IMAGE` row: it is required on the `local` executor for a role whose Dockerfile builds on `AGENT_IMAGE` (the starter `security-review`); unset, the role is skipped and `ard config check` fails. Link to the new troubleshooting heading. Say it takes a digest-pinned reference or a local image ID (`make agent-image`), not a tag.
  - Sentence above the table: `ard init` reads the variable too.
- `docs/site/troubleshooting.md`: new `## A role is skipped: agent_image_required`.
  - Quote the config check line and the dashboard line.
  - Fix: set `ARD_AGENT_IMAGE` for `ard serve` and `ard config check` and restart serve, or remove the role directory.
  - A pull request that already has `ard:executor:failed` needs the label removed to retry.
  - A second case: `base name (${AGENT_IMAGE}) should not be blank` with the variable set means the Dockerfile declares `ARG AGENT_IMAGE` after the first `FROM`. Take the starter update (`U` or `ard init --pr`; an edited file needs `--replace`), or move the `ARG` above the first `FROM`.
- `docs/site/roles/reviewers.md`, "Starter roles", `security-review` bullet: on the `local` executor it needs `ARD_AGENT_IMAGE`; without it the role is skipped and pull requests merge without a security review if the other requirements pass.
- `docs/site/getting-started.md`, "Initialise the repository": on the `local` executor, set `ARD_AGENT_IMAGE` (build with `make agent-image`) or remove `reviewers/security-review`; `ard init` prints a note when this applies.
- `docs/site/install.md`, Docker bullet: the security-review reviewer also needs `ARD_AGENT_IMAGE`.
- `docs/site/command-center.md`:
  - Dashboard section: the Tick box shows `! <name> skipped: needs ARD_AGENT_IMAGE` per skipped role.
  - "Starter update" bullet: the dialog names proposed roles that will be skipped.
  - "The config screen and help": the Executor section warns for each skipped role.
- `docs/site/operations.md`, "How an upgrade reaches the repository": `ard init`, the PR body and the `U` dialog say when a proposed role needs `ARD_AGENT_IMAGE`.

### Docs not changed
- `README.md`, `docs/site/roles/index.md`: they describe the role layout, which does not change.
- `docs/site/kubernetes.md`: `k8s` behaviour is unchanged.
- `docs/site/security.md`: its host-mode advice stays true; the review gap is stated in `reviewers.md`.
- `docs/runbooks/role-images.md`: covers cluster builds only.
- `docs/layout.md`: no new package.
- `.ard/VISION.md` and the other context docs: owned by humans.

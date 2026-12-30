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

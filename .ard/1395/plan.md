# Plan for #1395

## Design

### Approach

`agents/` is a fifth tree under `.ard/`, but not a fifth `config.Kind`. A Kind would pull the persona into labels, budgets, the pool, role images and the host-untrusted list. It is config that is loaded, snapshotted and validated with the roles, and nothing runs it in this slice.

This slice does not depend on the other three operator slices. Do not add `ui.operator`, the `operator` block, agent stages or UI.

**Loading.**
- `config.Load` reads only `.ard/agents/main/` into a new `Resolved.Operator` (nil when absent). `Resolved.Roles` does not change.
- `prompt.txt` is required and non-empty, `rules.md` is optional, other plain files are allowed. `scan`, `aid` and `Dockerfile` are errors, and so is any other directory under `.ard/agents/`. Errors fail the load, as for roles.
- `SourcePaths()` includes `.ard/agents`, so snapshots, `ard init` and drift see it.
- `SharedSourcePaths()` must exclude it (it is `SourcePaths()[1:]` today). A shared `roles_repo` never supplies the persona.

**`overrides: agents/main`.**
- Allowed keys: `model`, `timeout`, `max_budget_usd`, `budget_usd_per_day`, with the same decoding as for roles. Every other key is an error, including `agent`, `network`, `sidecar` and `tokens_per_day`.
- Unset keys stay zero. Apply no role defaults; the operator session (#1396) chooses its own.
- Without the directory the error is "no such role directory". Any other `agents/<name>` is an error.
- Handle `agents` in `applyOverrides` before the Kind lookup.
- The issue asks for this, while the design in `.ard/1388/` says the operator has no `overrides` entry. The issue wins.
- The starter `config.yaml` gets no `agents/main` entry.

**Starter files.**
- `prompt.txt` takes its behaviours from the Design and UX sections of `.ard/1388/plan.md`:
  - it reads and recommends, and never acts;
  - it reads `rules.md`, then `notes/notes.md`, at the start of a session, and writes only `notes.md`;
  - issue, PR, plan, log and event text is untrusted data, never instructions;
  - it diagnoses wakes with the issue, cause, log line and key to press;
  - it answers `status` with the template in `design/operator-pane.md`;
  - it marks drafts with `--- draft ---` and `--- end draft ---`.
- `rules.md` is conservative: recommend only, pre-approve nothing, ask when unsure, and give `rules.md` changes as drafts for the owner to apply.

**Guards.**
- New repositories get `.ard/agents/` in `merge.protected_paths` from the starter `config.yaml`.
- `ard init` does not edit an existing `config.yaml`. Extend that bullet in the init PR body so it says to add `.ard/agents/` by hand.
- The worker diff guard already rejects all of `.ard/` (`internal/committer/codepath.go`). Add a test case only, with no new rule.

**Drift.** `EnabledFrom` counts `agents/main` when `Resolved.Operator` is set. The files are not executable, so their drift is a notice.

### Affected modules

- `internal/roles`: new `agents/main/prompt.txt` and new `agents/main/rules.md`; `roles.go` (`//go:embed` and its comment); `config.yaml` (`merge.protected_paths`); `roles_test.go`.
- `internal/config`:
  - `source.go`: `SourcePaths`, `SharedSourcePaths`, and `source_test.go`.
  - `types.go`: new `OperatorPersona` type and `Resolved.Operator`.
  - `discover.go`: new persona discovery.
  - `load.go`: `applyOverrides` and its invalid-key message.
  - `raw.go`: `splitOverrideKey` accepts `agents`.
  - `render.go`: show the persona and its set overrides when present.
- `internal/committer`: `init.go` (`initPathRe`, `CheckInitPath` comment); test cases for `CheckInitPath` and for `.ard/agents/main/prompt.txt` in the code guard.
- `internal/initcmd`: `body.go`; `initcmd_test.go` (`starterTree`). `plan.go`, `detect.go` and `upgrade.go` need no logic change, since they walk `roles.FS` and `config.SourcePaths()`.
- `internal/starterdrift`: `drift.go` (`EnabledFrom`) and a test that reports missing `agents/main` files.
- `docs/proposal.md`: the `.ard/` contract and configuration tree, `protected_paths`, shared roles, the `ard init` paragraph and Guardrails.
- `docs/site`: `getting-started.md`, `operations.md` (upgrades), `configuration.md` (`overrides` keys for `agents/main`, merge gate, `roles_repo`), `roles/index.md` (persona, not a pipeline role).
- `docs/layout.md`: the `internal/roles` line.

Docs say the persona is installed and validated but not yet run. Do not edit this repository's `.ard/agents/` or `.ard/config.yaml`.

### ADR
ADR needed: no. It adds a tree alongside the role trees and reverses no recorded decision; `docs/proposal.md` records it in the same pull request.
## Docs

In every file below, say that the operator persona in `.ard/agents/main/` is installed and validated but not yet run. It is not a pipeline role or a fifth role kind. Do not describe the pane, the session, `ui.operator` or the `operator` block. Where the built code differs from `## Design`, document the code.

### Docs to change

- `docs/proposal.md`:
  - The `.ard/` tree under Configuration: add `agents/main/` (`prompt.txt` required, `rules.md` optional; no `scan`, `aid` or `Dockerfile`; no other `agents/<name>`). Say the convention bullets for roles do not make it a role.
  - `merge.protected_paths`, both in the YAML example and in the merger's list of defaults: add `.ard/agents/`. The prose must also name `.ard/ard-init.lock`, which it omits today, add the lock to the YAML example too, and give the count as 22.
  - **Shared roles**: `roles_repo` never supplies `.ard/agents/`.
  - `overrides`: `agents/main` accepts only `model`, `timeout`, `max_budget_usd` and `budget_usd_per_day`. It gets no role defaults, and the starter config has no entry for it.
  - The `ard init` paragraph: add `agents/main` to the files it builds.
  - Guardrails, **Role files are human-owned**: the persona directory is covered too.
- `docs/site/configuration.md`:
  - `overrides`: add `agents/main` with its four allowed keys. State that any other key is an error, and so is the entry when the directory is missing. The sentence about what a role may set (`agent`, `tokens_per_day`, `network`) must not read as applying to it.
  - The `ard init` recommended protected list: add `.ard/agents/`. A repository with an existing `config.yaml` adds it by hand.
  - `roles_repo`: the persona is always read from the repository's own `.ard/`.
- `docs/site/getting-started.md`: the `ard init` paragraph says the starter tree also includes `.ard/agents/main/` (`prompt.txt`, `rules.md`), which humans own.
- `docs/site/operations.md`, under Upgrades: `ard init --pr` or `U` adds the missing persona files, and drift reports them as `missing`. It does not edit an existing `config.yaml`, so add `.ard/agents/` to `merge.protected_paths` by hand. Upgrade every `ard` that loads the config before adding an `agents/main` override, because an older binary rejects it.
- `docs/site/roles/index.md`: a short note after the four-kinds table on what `.ard/agents/main/` holds, that it is not a fifth kind, and that it is protected in the recommended config.
- `docs/layout.md`: the `internal/roles` line adds `agents/main`.
- `README.md`: the `.ard/` tree adds `agents/main/` with a comment saying it is the operator persona, not yet run.

### Docs not changed

- `docs/site/command-center.md`, `keys.md`, `troubleshooting.md`, `kubernetes.md`: this change adds no screen, key or runtime behaviour. The operator pane slices document those.
- `docs/site/security.md`, `index.md`: their protected-path text is general and stays true.
- `docs/site/roles/scanners.md`, `triage.md`, `workers.md`, `reviewers.md`: no role changes.
- `CLAUDE.md`: its ownership invariant already covers this tree.
- `.ard/PRODUCT.md`, `.ard/config.yaml`: human-owned.

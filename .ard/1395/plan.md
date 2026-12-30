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

---
role: engineer
status: done
attempt: 1
---
Adds the `.ard/agents/main/` operator persona as a starter tree that `ard init` writes, `config.Load` validates and starter drift reports. It is not a role kind and nothing runs it yet.

## Changes
- `internal/roles`: new `agents/main/prompt.txt` and `rules.md`. They are embedded, and `.ard/agents/` is added to the starter `merge.protected_paths`.
- `internal/config`: new `Persona` type and `Resolved.Persona` (nil when absent), read by `discoverPersona`. `prompt.txt` is required and non-empty. `scan`, `aid`, `Dockerfile` and any other `agents/<name>` directory are errors. `overrides: agents/main` takes only `model`, `timeout`, `max_budget_usd` and `budget_usd_per_day`, with no role defaults. A missing directory gives "no such role directory". `SharedSourcePaths` now lists the four role trees explicitly, so `roles_repo` never supplies the persona. `config check` output shows the persona.
- `internal/committer/init.go`: `CheckInitPath` accepts `.ard/agents/main/**`.
- `internal/initcmd/body.go`: the init PR body tells owners of an existing config to add `.ard/agents/` by hand.
- `internal/starterdrift`: `EnabledFrom` counts `agents/main` when a persona is loaded.
- Docs: `docs/proposal.md` (tree, protected paths now 22 entries including the init lock, shared roles, overrides, `ard init`, guardrails), `docs/layout.md`, `README.md` and the site pages (configuration, getting-started, operations, roles/index).

## Testing
Ran `make fmt lint test`; all pass. Added or changed tests:
- persona load, error and override cases in `internal/config`;
- `SharedSourcePaths`;
- `TestStarterHasAgentsMain`;
- `CheckInitPath` cases;
- the code-guard rejection of `.ard/agents/main/*`;
- the init starter tree and PR body;
- the 22-entry protected-paths test;
- `EnabledFrom` and persona drift.

## Open issues
- The repo already had a `Resolved.OperatorPersona` bool (stat-based, used by the UI hint). It is kept and now set from the loaded persona. A bare `agents/main/` without `prompt.txt` now fails the load instead of counting as present.
- This repository's own `.ard/agents/` and `.ard/config.yaml` are untouched, as the issue says.

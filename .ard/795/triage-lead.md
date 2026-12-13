---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds a keyboard key map to the command center: one action registry in the UI package, a `keyboard:` config block with per-screen and global remapping, validation at load, help and footers that show the effective keys, and a key-dump command. The UI work the issue said it was waiting for (view 6 and the page-help issues 770 to 777) no longer shows as open, so this is routed to planning now. The engineer is the only triage role this repository has.

## Routing
- triage:engineer: plan the action registry, the move of every key handler in `internal/ui` onto resolved actions, config parsing and validation (key syntax, conflicts, keys that can't be unbound), help and footer changes, the `ard config keys` output, docs, and the tests and goldens.
- worker engineer: a code change across `internal/ui`, the config loader and the CLI, plus docs and tests.

## Open issues
- The issue leaves one decision to the owner: whether key maps can also come from a per-user file outside the repository (for example under the home directory or XDG config) as well as `.ard/config.yaml`. The issue recommends supporting both. The engineer should plan on that recommendation unless a maintainer decides otherwise before approving the plan. A per-user file would be the first config ard reads from outside the repository.
- No architect, product-manager, designer or documentation-planner role exists here, yet this change touches config schema, CLI output and user-visible keys in several packages. The maintainer should check the design closely when approving the plan.
- The diff will be large (every key handler, plus an arch or grep test). It might be better split into stages, such as the registry and config first and then the handlers screen by screen. The engineer should consider this.
- Any change to the `ard init` template must stay out of `.ard/config.yaml` and the other protected paths.

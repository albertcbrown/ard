---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The block is lifted: drift detection from the first part of this series is now on main (`internal/starterdrift`, with `ard serve` logging the result in `internal/servecmd/starterdrift.go`). This issue adds a command center notice for that result and a remappable action that opens the `ard-init` upgrade PR through the existing `committer.Init` path and the effect layer. It goes to the engineer for a plan and then to the engineer worker.

## Routing
- triage:engineer: plan the dashboard notice and its warning styling, the `starter_update` keymap action and its confirm dialog, how `ard serve` reuses the `ard init --pr` path through the effect layer (including `--dry-run` ledger entries and the existing-branch refusal), the toast and event, the optional status-issue comment, the `docs/proposal.md` update, and the tests.
- worker engineer: Go change across the command center, keymap, serve and committer/effects wiring, with tests using the fake GitHub and a docs update.

## Open issues
- The change spans several packages, adds a user-visible key and dialog, and changes documented behaviour. That would normally also go to the architect, designer and documentation-planner, but those triage roles do not exist here, so the engineer's plan must settle those points too.
- Consistent with CLAUDE.md invariant 3 and PRODUCT.md, Non-goals ("ard writing `main` outside `.ard/<issue#>/`"): role files are only proposed on the `ard-init` branch through a PR a human merges, and `ard serve` never writes the local tree.
- The PR will change `.ard/` role files only when an operator confirms the action at runtime. The code change itself does not touch `.ard/` role directories, `.ard/config.yaml` or `.github/`.
- The third part of this series (documentation) should follow this change.

---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This stage is no longer blocked. Stage 1 (#865) and stage 2 (#866) are both on main now: the action registry is in internal/keymap and the keyboard config block, including config.local.yaml, is in internal/config. The work is a refactor of the job page, scanner page, run-now and dashboard limits key handlers in internal/ui, and #795 already settles the design, so it goes to the engineer for planning and implementation.

## Routing
- triage:engineer: plan which key arms in jobpage.go, scannerpage.go, runnow.go and dashboard_limits.go move onto actions, how input mode and the y/N prompt keys stay fixed, and the remap tests and golden checks.
- worker engineer: refactor the handlers inside internal/ui and add UI tests.

## Open issues
- Siblings #867 and #868 already have engineer plans that change shared key-handling code in internal/ui (for example keys.go and model.go). This stage should reuse their helpers and land after them to avoid merge conflicts.
- #900 also plans changes to internal/ui/jobpage.go and its tests. Landing it and this stage one after the other will avoid conflicts.
- The design did not need product, architecture or design triage: it was settled in #795, and the triage roles for those areas do not exist in this repository.

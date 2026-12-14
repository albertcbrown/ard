---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This stage is unblocked. The key map plumbing from stage 3a (#867) is now on main: the Model has WithKeyMap and internal/ui imports internal/keymap. Stages 1 and 2 had already landed. The remaining work is a refactor of the job page, scanner page and run-now key handlers in internal/ui, and #795 already settles the design, so it goes back to the engineer for planning and then implementation.

## Routing
- triage:engineer: plan which key arms in jobpage.go, scannerpage.go and runnow.go move onto actions using #867's helpers, how input mode and the y/N prompt keys stay fixed, and the remap tests and golden checks.
- worker engineer: refactor the handlers inside internal/ui and add UI tests.

## Open issues
- The earlier engineer triage found that dashboard_limits.go has no key handler, and that the run-now `n` arm may already have moved with #867's keys.go work. The plan should confirm what is left so the scope is not overstated.
- #868 also changes shared key-handling code in internal/ui (keys.go, model.go). Reuse its helpers and land the two stages one after the other.
- #900 also plans changes to internal/ui/jobpage.go and its tests. Land it and this stage one after the other.
- No product, architecture or design triage roles exist in this repository. The design was settled in #795, so none is needed.

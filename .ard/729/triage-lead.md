---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds a read-only config screen to the command center, a host-mode header badge, and moves the standing host-executor warning out of the actionable lists into a new snapshot config view. The change spans internal/snapshot, internal/servecmd and internal/ui plus docs, and only the engineer triage role exists, so the engineer plans it and the engineer worker implements it.

## Routing
- triage:engineer: implementation steps across snapshot, servecmd and ui, the new snapshot.Config view, redaction of credential names and paths, golden-frame updates and the test plan.
- worker engineer: code, tests, goldens and the docs/proposal.md command-center update.

## Open issues
- No product-manager, designer, architect or documentation-planner triage roles exist, so the engineer's plan must also cover the screen layout, the package boundary (internal/ui must not import github, config or executor) and the help, footer and docs updates.
- The change touches user-visible command-center behaviour and adds a key binding; a maintainer may want to check the plan before approving it.

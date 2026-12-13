---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds page-specific help for the Dashboard view of the command center. It reuses the per-view help builder that is already on main in internal/ui/help.go, adds a table test that checks the help list against the key handler, refreshes the footer and goldens, and updates the key description in docs/proposal.md. The work stays inside the UI package plus one doc, so the engineer can plan it alone.

## Routing
- triage:engineer: list every key that works on the Dashboard, write the help sections and footer within 80 cells, add the table test, and plan the golden and docs/proposal.md updates.
- worker engineer: UI change, tests, regenerated goldens and the docs update.

## Open issues
- This repository has no product-manager, designer or documentation-planner triage roles, so the engineer's plan also has to cover the help wording, the footer layout and the docs/proposal.md update.
- The per-view help builder from the earlier view 2 work is already present on main, so nothing blocks this issue. If the Dashboard and view 2 bind the same key to different actions, the PR should point that out and not rebind the key.

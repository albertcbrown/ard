---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds page-specific help and an updated footer for the command center's issue detail page. It builds on the help helpers already in internal/ui/help.go, adds a table test, regenerates goldens and updates docs/proposal.md. The engineer plans the key inventory and test before the engineer worker implements it.

## Routing
- triage:engineer: list the keys handled on the issue detail page (detail.go, keys.go), group them for help, set the footer within 80 cells, and plan the table test, the golden regeneration and the docs update.
- worker engineer: UI help and footer change in internal/ui with tests, goldens and the docs/proposal.md update.

## Open issues
- No product-manager, designer or documentation-planner triage role exists, so the engineer's plan must also cover the user-facing wording and the docs change.
- Sibling issues 770, 771, 772, 773, 775, 776 and 777 all edit internal/ui/help.go, help_test.go and docs/proposal.md. Expect merge conflicts if they run at the same time.

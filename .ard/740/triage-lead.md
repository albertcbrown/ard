---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This renames the command center's second view from "Pods" to "Issues". It also lists the five view names in help, adds a view-2 bullet to docs/proposal.md and regenerates the affected goldens. The change stays inside internal/ui and one design doc, so only the engineer needs to plan it before the engineer worker implements it.

## Routing
- triage:engineer: list the steps for the label change, the help text addition, the proposal bullet, the header and help tests, and the golden regeneration.
- worker engineer: a small UI label and help change in internal/ui, plus updated goldens and a docs edit.

## Open issues
- The view-name array has moved: it is now at internal/ui/model.go line 184, not line 165. The planner should locate it by name.
- The owner still has two decisions to confirm. The plan uses the issue's defaults unless a maintainer says otherwise:
  - The Dashboard's Issues box keeps its title. The other option is to rename it to "Open issues".
  - View 2 keeps showing PR-hold and queued-slot cards.
- No product-manager, designer or documentation-planner triage role exists in this repository, so the engineer's plan also covers the help wording and the proposal bullet.

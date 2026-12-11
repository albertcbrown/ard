---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The command center's ETAs should show a live countdown of time remaining, and an overdue duration once a job outlasts its median, instead of a UTC clock time. This is a clear UI change: one shared duration formatter in internal/ui, a small addition to the snapshot ETA type for the overrun case, regenerated goldens, and a wording update in docs/proposal.md. The engineer plans it and the engineer worker implements it.

## Routing
- triage:engineer: plan the shared formatter, the overdue field on the snapshot ETA, the four render sites (dashboard, master-detail, calm, detail), how tests inject a fixed clock for the goldens, and the docs/proposal.md wording.
- worker engineer: code change in internal/ui and internal/snapshot, with table, tick and overdue tests, regenerated goldens, and the docs update.

## Open issues
- Issue #737 needs the same formatter. Neither issue blocks the other. Whichever lands first adds the helper, and the other should reuse it. The engineer should check whether #737 has already added one.
- No product-manager, designer or documentation-planner triage role exists in this repository. The owner has already settled the format in a comment. The issue leaves one choice to the plan: where to show the absolute time as a suffix. The plan must make that choice the same way in every view.
- eng-review runs on every pull request, since config.yaml gives it no when: rule, so no review entry is added.

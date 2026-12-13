---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This narrows the Done column in the command center's Agents view to issues closed as completed in the last 24 hours. Each card gets its total cost and merged PR, and the detail shows time to complete and a job count by stage. The dependency this issue names, the PR slot from #791, appears to have landed on main (commit bab9144, PR #861, and stages.go already has the PR cell), so the work can start now. The engineer plans it, and the engineer worker implements it.

## Routing
- triage:engineer: implementation steps for the snapshot fields (close time, merged PR, first job time, per-stage job counts), taken from the issues cache and jobs table; the Done column and detail changes in internal/ui/stages.go; golden updates; the docs/proposal.md update; and the test plan.
- worker engineer: Go change across internal/snapshot and internal/ui with table tests and goldens, plus the docs edit.

## Open issues
- The repository has no product-manager, architect, designer or documentation-planner triage roles, so the engineer's plan has to cover the user-visible card and detail format and the docs update.
- The engineer should confirm that the issues cache stores the close reason and close time, and how the merged PR that closed an issue can be found without a GitHub call from the UI. If either is missing, the cache must start recording it.

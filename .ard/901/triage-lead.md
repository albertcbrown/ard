---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Part B of the issue-detail split: open and closed issues get one detail page layout, the jobs table lists jobs oldest first with live duration for a running job, and the description keeps its line breaks. The change sits in the UI package. Part A's data (IssueJobs, closed issue facts, the cache-window check) is already on main, so this part can start now.

## Routing
- triage:engineer: steps for the shared layout, the oldest-first ordering with the matching openJob index flip, selection on open and row restore, description rendering, the beyond-window note, the goldens at 80 and 120 columns, and the proposal update.
- worker engineer: UI code change with golden and unit tests, plus the docs/proposal.md issue-detail bullet.

## Open issues
- Only triage:engineer exists. No product-manager, designer or documentation-planner role is configured, so this user-visible UI change and its proposal update are planned by the engineer alone. The design was already reviewed upstream in the parent issue.
- The key-map work on the detail page (#925, #927) changed detail key handling recently. The plan should be built against current main.

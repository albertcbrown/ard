---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds a sixth command-center view, a searchable, filterable and sortable issue table that opens the existing issue detail page. It also renames view 2 to Agents and moves issue search and filters to the new view. All the work sits in the terminal UI package, its snapshot data, goldens and docs/proposal.md, so the engineer plans it and the engineer worker builds it.

## Routing
- triage:engineer: plan the view, its table layout for each width band, search, filter and sort state, the snapshot fields it needs (assignees, closed issues, cost), the rename, help, goldens and the docs/proposal.md update.
- worker engineer: UI and snapshot code with table tests, goldens at the four sizes and docs in the same PR.

## Open issues
- The issue lists view-2 issues it waits for. The snapshot issue cache, the reload code and per-view help have already landed on main, and the input lists no other open ard issues, so I am routing it now. The engineer should check that nothing it depends on is still open.
- The issue cache in internal/snapshot/issues.go has labels and body but no assignees. The plan must add assignees and decide how long closed issues are kept.
- The owner's comment of 2026-12-10 overrides parts of the original proposal. View 6 owns all issue filters and search, and slash on Agents jumps to it. The f and F keys cycle open, closed and all. The workable filter becomes the pending status. The reload key works on both views. The plan should follow the comment where the two disagree.
- No product-manager, designer, architect or documentation-planner role exists, so the engineer's plan has to cover those concerns too.

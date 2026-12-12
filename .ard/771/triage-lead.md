---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds page-specific help and an updated footer for the command center's master-detail view, built on the existing per-view help function in internal/ui/help.go. The change stays inside the internal/ui package plus its goldens and the key description in docs/proposal.md, so the engineer can plan it directly.

## Routing
- triage:engineer: list every key that the master-detail view handles today, define the help groups and the footer, and plan the table test against the key handler plus the golden regeneration.
- worker engineer: UI code change in internal/ui, tests, goldens and the docs/proposal.md update.

## Open issues
- The view-specific help function the issue builds on is already in internal/ui/help.go, so this does not wait on the earlier help issue.
- Sibling issues 772 to 777 make the same kind of change to other views and will touch the same help and footer code and docs/proposal.md section. Expect merge conflicts if they run in parallel.
- No product-manager, architect, designer or documentation-planner triage roles exist in this repository, so the engineer's plan also has to cover the user-visible wording and the docs update.

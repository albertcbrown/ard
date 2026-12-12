---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds page-specific help and a matching footer for the Timeline view of the command center. It reuses the existing per-view help in internal/ui/help.go and adds a test that checks the help list against the key handler, then updates the goldens and docs/proposal.md. The change stays inside the ui package and follows a pattern that is already in place, so only the engineer needs to plan it.

## Routing
- triage:engineer: list every key that works on the Timeline today (timeline.go, keys.go), plan the help sections, the footer within 80 cells, the table test against the key handler, the golden regeneration and the docs/proposal.md update.
- worker engineer: change to the ui package with tests and goldens, plus the docs edit.

## Open issues
- The sibling issues 770, 771 and 773 to 777 all edit internal/ui/help.go, the footer and docs/proposal.md. Expect merge conflicts if they run at the same time, so landing them one after another is safer.
- Only triage:engineer is routed because product-manager, designer and documentation-planner roles do not exist here. The help wording and the footer choice will get no separate design review.

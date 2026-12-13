---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds page-specific help and a matching footer to the command center's job detail page. It reuses the per-view help helpers that already exist in internal/ui/help.go and adds a table test that checks the help list against the key handler. It also regenerates the goldens and updates docs/proposal.md. The work stays inside the ui package and follows a pattern that is already in place, so only the engineer needs to plan it.

## Routing
- triage:engineer: list every key that works on the job detail page today (jobpage.go, keys.go) and mark the ones that need a selection. Plan the grouped help sections, the footer within 80 cells, the table test against the job page key handler, the golden regeneration and the docs/proposal.md update.
- worker engineer: change to internal/ui with tests and goldens, plus the docs edit.

## Open issues
- Sibling issues for other views (#772, #773, #774, #776, #777) will probably edit the same files: internal/ui/help.go, help_test.go, the goldens and docs/proposal.md. Expect merge conflicts if they run at the same time.
- Any key on this page that means something different from view 2 should be raised in the PR, not silently rebound.

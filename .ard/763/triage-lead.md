---
role: lead
status: blocked
attempt: 1
---
This is a clear UI change to view 2 of the command center: put the owner's column first and split the intake column into stacked Scanners and Triage sections. It should not start yet. It rewrites the same column layout in internal/ui/stages.go that #759 and #742 change, and neither has merged to main. Both PRs have an approving eng-review, but the stage table, the stageOf rule and the goldens on main still predate them.

## Routing
- Waits for #759, which itself waits for #742, to merge. Once they land, route to triage:engineer for the implementation steps and test plan, with worker engineer. Both roles exist, and no other triage role does.

## Open issues
- After #759 lands, a maintainer should unblock this issue so it is triaged against the new stages.go. Running it earlier would mean conflicting edits and goldens regenerated twice.
- The issue also names #740, #741 and #743 as touching stages.go. They are not hard blockers, but any of them still open will conflict too. The help and footer item depends on #743's text.
- The stIntake/stYou constant reorder changes column indices that the navigation code uses. The engineer plan should list every use.

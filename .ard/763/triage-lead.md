---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a UI change to view 2 of the command center. The owner's column moves first, and the intake column splits into stacked Scanners and Triage sections, each with its own count and countdown. Its earlier blockers, #742 and #759, are now on main, so it can go to the engineer for a plan. Only engineer roles exist, so no other triage role is routed.

## Routing
- triage:engineer: implementation steps for the column reorder, the stageOf split, section heights, navigation, regenerated goldens and the docs/proposal.md update, plus the test plan.
- worker engineer: code change in internal/ui with table tests and golden updates. No network needed.

## Open issues
- #743 (view-2 help and footer) has a plan but no worker output yet. The help and footer part of this issue depends on #743's text, and both edit internal/ui/stages.go. The engineer plan should say whether to wait for #743 or rebase on it.
- Reordering the stIntake and stYou constants changes the column indices that navigation and the layout code use. The plan should list every use.
- The issue asks for a design and user-visible behaviour change (layout, navigation, the n key on scanner cards), but no product-manager, designer or architect triage role exists. A maintainer reviews those choices when approving the plan.

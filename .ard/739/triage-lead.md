---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This changes the command center's view 1 Issues box. It will show only open issues that have at least one ard: label, drop closed issues from the cache when a reader call sees them closed, and replace the misleading done reason on idle open issues. The work is in the UI dashboard and the serve command's caching reader, with tests, regenerated goldens and an update to docs/proposal.md. The engineer triage role can plan it directly, since it is the only triage role besides lead.

## Routing
- triage:engineer: plan the dashRows filter helper, the cachingReader GetIssue and ListIssues pass-throughs, the new idle reason and mark, the golden regeneration and the docs/proposal.md update.
- worker engineer: Go changes in internal/ui and internal/servecmd, with table tests, a cachingReader test, regenerated goldens and the docs edit.

## Open issues
- The issue asks the owner to choose the idle-row reason: show the furthest-along stage label (or idle), or keep done. Item 4 of the plan should follow the stage-label proposal unless the owner says otherwise before the plan is approved.
- The issue pairs with #744 (view 2 filters share the same helper) and #745 (full refresh). It does not depend on either, but the helper's name and location should stay stable so #744 can reuse it.
- This is a user-visible change to command-center output. No product-manager, designer or documentation-planner triage role exists, so the engineer's plan must cover the docs update.

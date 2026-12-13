---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a controller bug in the triage loop. When a maintainer follows the regate comment and re-applies the pending label to an issue whose lead has already run, the label is never cleared, so the worker gate skips the issue without logging why. The fix belongs in the triage package (claim, fan-in and regate handling in internal/triage) plus an info-level log line, so the engineer plans it and the engineer worker implements it.

## Routing
- triage:engineer: choose one of the three proposed fixes and keep it consistent with the regate comment text. Plan the regression test (regate, re-apply, triage done, approved, then a start verdict) and the info-level skip log for approved issues.
- worker engineer: Go change in internal/triage with tests, plus a docs/proposal.md update if the regate instructions or label rules change.

## Open issues
- Picking a fix changes label-state rules, which docs/proposal.md documents. Only the engineer triage role exists here (no architect or documentation-planner), so a maintainer should confirm the chosen option when approving the plan.
- Open issues #881 to #884 also touch docs/proposal.md, in different sections. Expect possible merge conflicts, but nothing blocks this work.

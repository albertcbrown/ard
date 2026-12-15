---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reports one unused helper function in the controller package's approvals file, and a search finds no callers. The fix is a narrow dead-code removal that changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the helper has no callers, including in tests, and plan its removal plus the lint and test run.
- worker engineer: delete the unused function and any import it alone needed.

## Open issues
None.

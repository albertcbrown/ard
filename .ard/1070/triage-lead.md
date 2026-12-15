---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found one ineffectual assignment in the issue detail view in internal/ui/detail.go. The fix is local and changes nothing a user sees: drop the dead assignment, or use the value. Only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the assignment is dead (the fallback branch builds its header without the variable) and plan the one-line removal plus a lint and test run.
- worker engineer: small code cleanup in internal/ui with no change in behaviour.

## Open issues
- Issue #1068 also edits internal/ui (related.go), but its plan names different files, so the two should not conflict.

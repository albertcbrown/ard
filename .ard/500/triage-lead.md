---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner reported three exported methods on the live effects type in internal/effects that have no doc comments. The fix is adding Go doc comments in one file with no behaviour change, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three methods in internal/effects/live.go and the doc comment each needs, plus the lint and test run.
- worker engineer: comment-only change to one Go file.

## Open issues
None.

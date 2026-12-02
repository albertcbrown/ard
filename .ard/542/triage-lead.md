---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported identifiers in internal/janitor/janitor.go that have no doc comment: two methods and one const block. The fix is to add Go doc comments in that one file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three declarations, the comment wording that follows Go doc conventions, and the lint and test run.
- worker engineer: add the doc comments in internal/janitor/janitor.go.

## Open issues
None.

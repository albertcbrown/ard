---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on TokenAuth in internal/github/auth.go that have no doc comments. The fix is to add Go doc comments to those three methods in one file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the three declarations and how the comments should read, then plan the check with make lint test.
- worker engineer: add doc comments to the three TokenAuth methods.

## Open issues
None.

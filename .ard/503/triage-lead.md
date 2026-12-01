---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found two exported methods in the internal effects package, Live.UpdateLabel and Live.UpdatePR, that have no doc comments. The fix is to add a Go doc comment above each one in a single file. It changes no behaviour and no public interface, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the two doc comments to add in internal/effects/live.go, each starting with the method's name, and the lint and test run.
- worker engineer: comment-only edit to one file.

## Open issues
None.

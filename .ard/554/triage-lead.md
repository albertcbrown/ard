---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found one exported method in internal/worker that has no doc comment: the String method on Reject in guard.go. The fix is a single doc comment in one file. It does not change behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the declaration and the wording of the comment, and note that the worker runs make lint test.
- worker engineer: add a Go doc comment that starts with the method name, with no code change.

## Open issues
None.

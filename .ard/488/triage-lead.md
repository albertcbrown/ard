---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found two exported methods on GuardError in internal/committer/errors.go with no doc comments. The fix is to add a Go doc comment to each, with no change to behaviour, so the engineer alone plans it.

## Routing
- triage:engineer: name the two declarations, say what each comment should state, and confirm the lint and test run.
- worker engineer: comment-only change in one file.

## Open issues
None.

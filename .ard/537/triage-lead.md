---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found one exported method in the internal GitHub test fake that has no doc comment. The fix is one Go doc comment in one file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the declaration and the comment wording, and confirm that `make lint test` still passes.
- worker engineer: add the doc comment to `internal/github/fake/fake.go`.

## Open issues
None.

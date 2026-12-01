---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported declarations in the internal/closeout package that have no Go doc comments: one method and two const blocks. Adding the comments is a narrow change to comments only, inside one internal package, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three declarations to document (next.go, plan.go, closeout.go) and confirm that make lint test still passes.
- worker engineer: add the doc comments, with no change to behaviour.

## Open issues
None.

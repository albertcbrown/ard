---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the live effects implementation that have no doc comments. The fix only adds comments in one Go file and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the three methods and the comment wording, and list the checks to run (build, vet, tests).
- worker engineer: add doc comments in the effects package's live.go file.

## Open issues
None.

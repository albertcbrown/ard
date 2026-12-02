---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found one exported const block in the internal query package that has no doc comment. The fix is a one-line comment above that block in one file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the comment text and that the lint and test run stay green.
- worker engineer: add the doc comment to the const block in internal/github/query/query.go.

## Open issues
None.

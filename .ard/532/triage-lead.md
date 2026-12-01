---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner reported three exported methods on the GitHub test fake that have no doc comments. The fix is to add comments in one file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the three methods in internal/github/fake/fake.go and the doc comment to add above each, then confirm that make lint test passes.
- worker engineer: add the doc comments. The change is limited to one test-support file.

## Open issues
None.

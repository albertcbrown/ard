---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the GitHub fake in internal/github/fake that have no doc comments. The fix is to add Go doc comments in one test-support file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the three declarations and the expected comment wording, and plan the lint and test run.
- worker engineer: add doc comments to internal/github/fake/fake.go.

## Open issues
None.

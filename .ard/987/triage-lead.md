---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports that the exported InputDir function in internal/agentjob has no test that calls it by name. The fix is a small unit test in that package with no change to behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the test file and the cases InputDir should cover.
- worker engineer: add the unit test in internal/agentjob.

## Open issues
None.

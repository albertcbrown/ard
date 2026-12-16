---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported one unused struct type in the merger package. The likely fix is deleting the dead type in one file, with no change in behaviour or interfaces, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the type has no remaining references, including in tests and files behind build tags, and plan removing it with a lint and test run.
- worker engineer: removes dead code in internal/merger and runs make lint test.

## Open issues
None.

---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported one unused struct field in the worker loop package. Nothing in the repository reads or writes that field, so the fix is to delete one line in one file with no change in behaviour. Only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the field has no references, then plan its removal and a run of make lint test.
- worker engineer: delete the unused field in internal/worker/loop.go.

## Open issues
None.

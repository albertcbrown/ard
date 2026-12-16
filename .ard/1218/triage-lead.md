---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reports one unused helper, defined once in the reaper package's test harness and never referenced. The fix is a small test-only cleanup, either deleting the helper or using it, so only the engineer needs to plan it.

## Routing
- triage:engineer: decide whether to delete the unused test helper or use it, and confirm that the lint and test run is clean.
- worker engineer: a one-file change in the reaper package's tests.

## Open issues
None.

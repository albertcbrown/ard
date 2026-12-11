---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner flagged a dead assignment in one test in the internal/ui package. In that test, a model value is assigned after an update and then never read. The fix is local to one test file and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: decide whether to drop the unused assignment or to add an assertion on the updated model, and confirm that make lint and test pass.
- worker engineer: one-line test-only change in internal/ui/hold_test.go.

## Open issues
None.

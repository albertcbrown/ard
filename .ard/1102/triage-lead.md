---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported staticcheck QF1001 (De Morgan's law simplification) in two files of internal/closeout. These are local boolean rewrites with no change in behaviour, so only the engineer is needed to plan them.

## Routing
- triage:engineer: list the flagged conditions in internal/closeout/plan_test.go and internal/closeout/rolefile.go, state the equivalent rewrites, and plan the lint and test run.
- worker engineer: rewrite the conditions without changing behaviour and confirm make lint test passes.

## Open issues
None.

---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A lint scanner finding in one test file of the controller package: two lines compute a remaining duration by subtracting the current time, and staticcheck prefers time.Until for this. It is a narrow, behaviour-neutral fix in test code, so only the engineer plans it.

## Routing
- triage:engineer: confirm both reported lines in internal/controller/scheduler_test.go and the lint and test run.
- worker engineer: replace the two expressions with time.Until and run make lint test.

## Open issues
None.

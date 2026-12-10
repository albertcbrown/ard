---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three functions in internal/prwatch/loop.go that no test runs. Adding tests is a narrow change to one package with no user-visible behaviour, so it only needs the engineer's plan and the engineer worker.

## Routing
- triage:engineer: plan tests that run Loop.TickTimeout, Loop.appID and tick.logOnce, using the existing prwatch test harness and fakes.
- worker engineer: add the unit tests and confirm with make lint test.

## Open issues
None.

---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reported two exported methods in internal/reviewfix that the tests don't cover: Loop.TickTimeout and Loop.RequestRound. The fix adds tests to that one package and changes no production code or behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan tests in internal/reviewfix that call Loop.TickTimeout and Loop.RequestRound by name and run them. The existing loop_test.go and harness_test.go can serve as the base.
- worker engineer: add the tests and run make lint test.

## Open issues
None.

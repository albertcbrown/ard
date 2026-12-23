---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports three small unexported methods on the limits-notify gate in the serve command package that no test runs. The fix is test-only work in one package, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan unit tests that call Ready, Summarize and MissedCount on lazyGate, covering both the case where the limits book opens and the case where it fails.
- worker engineer: add the tests in internal/servecmd without changing behaviour.

## Open issues
None.

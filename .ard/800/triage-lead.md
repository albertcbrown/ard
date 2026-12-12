---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports that one small unexported method in the serve command package, which finds a finished job's committed log, never runs in tests. The fix is a test-only change in one package, so only the engineer plans it and the engineer worker writes it.

## Routing
- triage:engineer: plan unit tests for the method's three paths (job lookup error, log file present, no log committed) using the job page source's existing test fixtures.
- worker engineer: add the tests in the serve command package, with no change to production code.

## Open issues
None.

---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three functions in the internal/closeout package that no test exercises by name or runs: ReviewPassed, Sanitize and the adapter's Commit method. The fix is new unit tests in that one package with no change to behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the test cases for each of the three findings, including how to run adapter.Commit without touching real git or GitHub, and the test command.
- worker engineer: add the tests in internal/closeout.

## Open issues
None.

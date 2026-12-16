---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports that two exported functions in internal/costblock, Locate and ValidRow, are not called by name from any test. The fix adds unit tests to the package's existing test file and does not change production code, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the cases for Locate (found, missing and malformed markers) and ValidRow (valid and invalid stage and role), and the test command.
- worker engineer: add the tests to internal/costblock/costblock_test.go.

## Open issues
None.

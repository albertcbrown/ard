---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports three exported functions in the mirror package that tests do not run or call by name. Adding unit tests in that package's existing test files is a narrow, test-only change, so the engineer can plan it alone.

## Routing
- triage:engineer: write test steps for Mirror.Drop, Staleness.LastPoll and StaleAfter, and confirm the coverage command the scanner uses.
- worker engineer: add the unit tests in internal/mirror.

## Open issues
- Open issue #1110 also plans changes to internal/mirror/mirror.go. This change only adds tests, but if #1110 lands first the new tests may need small edits.

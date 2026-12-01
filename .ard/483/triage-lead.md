---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three exported functions in internal/closeout that no test calls by name: NewCommitter, NetworkRound and ReviewChanged. The fix is test-only work inside that one package, with no change to behaviour, interfaces or dependencies, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan unit tests that call each of the three functions by name, including the nil main-committer branch of NewCommitter's adapter and the paths in ReviewChanged that tests do not yet run.
- worker engineer: add the tests to the existing internal/closeout test files and run make lint test.

## Open issues
None.

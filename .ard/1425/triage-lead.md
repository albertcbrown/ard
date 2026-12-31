---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports three exported functions in the closeout package (ScopeOf, RenderScope and LinesOf in network.go) that no test calls by name. The fix is to add unit tests only, with no change to production code, so the engineer plans it alone.

## Routing
- triage:engineer: name the test cases for the three functions, with a fake close-out source covering the error, decode-failure, newest-wins and none-found paths, and the existing tests in that package to follow.
- worker engineer: add the tests and run make lint test.

## Open issues
None.

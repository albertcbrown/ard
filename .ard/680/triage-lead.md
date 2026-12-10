---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports that the reviewers loop's one-line TickTimeout method in internal/reviewer is never executed by tests. The fix is a small unit test in that package that calls the method and checks the five-minute value, with no production code change, so only the engineer triage role is needed.

## Routing
- triage:engineer: name the test file and the assertion, and confirm the scanner's condition (called by name and executed under the module's tests) is met.
- worker engineer: add the unit test in internal/reviewer and run make lint test.

## Open issues
None.

---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports that one small unexported helper in the worker package's pull-request code has no test coverage. The fix is a unit test only, with no change to behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the test file and the cases (empty input, embedded backquotes, collapsed whitespace) and the test command.
- worker engineer: add the unit test in internal/worker.

## Open issues
None.

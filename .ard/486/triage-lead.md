---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports two exported functions in the executor package that no test calls by name. The fix adds unit tests to the existing test files in that one package, with no change to behaviour or interfaces, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the test cases for the GitHub env-name check and the input-path check, and the test command to run.
- worker engineer: add the unit tests to the executor package's existing test files.

## Open issues
None.

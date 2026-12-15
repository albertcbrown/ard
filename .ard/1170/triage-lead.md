---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three small exported label helpers in internal/prgate (Blocked, HasLabel, HasAny) that no test calls by name. The fix is to add unit tests in the existing test files of that one package. Production code and behaviour stay the same, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the table-driven test cases for the three helpers in internal/prgate's tests and name the test command to run.
- worker engineer: add the tests. Only test files change.

## Open issues
None.

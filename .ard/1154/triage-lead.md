---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three exported functions in internal/budget that no test calls by name: Ceiling, Override.SetLog and TokenCap.Blocked. The fix only adds tests to the package's existing test files and doesn't change behaviour, so it needs just the engineer.

## Routing
- triage:engineer: list the test cases for each function and the test command.
- worker engineer: add unit tests to internal/budget/override_test.go and internal/budget/tokens_test.go.

## Open issues
None.

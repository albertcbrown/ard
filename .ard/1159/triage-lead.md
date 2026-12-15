---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A missing-tests scanner finding: two exported functions in the internal/deps package, Ignored and WouldCycle, are already exercised indirectly, but no test calls either one by name. The fix is to add unit tests in that package's existing test file. No production code changes, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the cases each function's tests should cover, with the target file internal/deps/deps_test.go, plus the test command.
- worker engineer: add the tests.

## Open issues
None.

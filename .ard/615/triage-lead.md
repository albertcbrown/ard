---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found two small unexported helpers in internal/github that no test runs: the context-aware sleep in transport.go and the nil-safe string helper in convert.go. The fix is test-only and stays in one package, so the engineer plans it and the engineer worker writes it.

## Routing
- triage:engineer: plan unit tests in the package that cover both helpers. For the sleep helper that means a non-positive duration, a timer that fires and a cancelled context. For the string helper that means nil and non-nil input.
- worker engineer: add the tests in the existing internal/github test files. No production code changes.

## Open issues
None.

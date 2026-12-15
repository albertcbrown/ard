---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three exported helpers in internal/agent/display.go (HeadLines, PlainOrMalformed, ResultPreview) that no test calls by name. The fix is test-only and stays in one package, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the cases to add to internal/agent/display_test.go so each function is called by name and runs, including the line of HeadLines that tests do not yet reach.
- worker engineer: add the unit tests and run make lint test.

## Open issues
None.

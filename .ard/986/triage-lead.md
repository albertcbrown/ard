---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found that two exported helpers in internal/agent/display.go, Summary and ResultSummary, have no unit test that calls them by name. The fix only adds tests inside one package and changes no behaviour, so the engineer alone plans it.

## Routing
- triage:engineer: write the test cases (truncation, multi-line input, the empty result, the line-count suffix) and the test command.
- worker engineer: add a test file in internal/agent that calls both functions.

## Open issues
- Issue #987 covers the sibling package internal/agentjob. It does not overlap with this one.

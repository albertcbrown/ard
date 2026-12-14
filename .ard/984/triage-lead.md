---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three small unexported helpers in internal/ui that no test runs: checkbox and ilBarRows in issuelist.go, and jobName in detail.go. The fix only adds unit tests inside one package and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan tests that run all three helpers, and name the test run.
- worker engineer: add the unit tests in internal/ui.

## Open issues
- Open issues 983 and 985 are also missing-tests findings for internal/ui. Their changes may touch the same test files, so their pull requests could conflict with this one. The engineer should keep this change to its own test cases.

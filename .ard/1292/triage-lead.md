---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reported three small unexported helpers in the servecmd package that no test runs. Adding unit tests in that one package fixes all three. It needs no design work and changes nothing users can see, so only the engineer has to plan it.

## Routing
- triage:engineer: name the test files and cases that will run each of the three helpers, and confirm the test command.
- worker engineer: add tests in the servecmd package only.

## Open issues
- Open issues 1279 and 1269 also have plans that touch servecmd (dispatch.go and triage.go). This issue should only add test files, so they are unlikely to collide, but the engineer should keep production code unchanged.

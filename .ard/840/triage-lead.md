---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three exported functions in internal/timefmt that no test calls by name. Fixing this only means adding tests to the existing package test file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the test cases for Zone.ClockSec, IsSet and LogReplaceAttrCurrent in internal/timefmt/timefmt_test.go, and give the test command.
- worker engineer: add the unit tests.

## Open issues
- Issues #841 and #842 are scanner findings for the same package and will probably edit the same test file. Expect merge conflicts if they run at the same time.

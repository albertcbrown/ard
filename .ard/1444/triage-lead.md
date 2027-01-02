---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found that one exported function in internal/closeout is already covered by the module's tests, but no test calls it by name. The fix is a unit test that calls it directly. Behaviour, interfaces and docs stay the same, so only the engineer needs to plan it.

## Routing
- triage:engineer: choose the test file and cases for PlanSectionLines, and the test command.
- worker engineer: add the unit test.

## Open issues
- The plan for issue #1410 also names internal/closeout/allow.go. This change only adds a test, so it need not wait for #1410. If #1410 renames or changes PlanSectionLines, whichever lands second may need a small follow-up.

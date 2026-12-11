---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three small unexported methods in the serve command's controls (the slot up and slot down wrappers and the configured max-pods helper) that no test runs. The fix is test-only, goes into the existing controls test file in one package and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan test cases that run the slot up and slot down paths (pool ready and pool not ready) and the max-pods helper with and without a loaded config.
- worker engineer: add the unit tests in the servecmd package and run the configured lint and test command.

## Open issues
None.

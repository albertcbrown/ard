---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports that three exported render functions in the limits notify package are run by the tests but never called by name. The fix only adds tests to the package's existing test file and changes no behaviour, so it needs just the engineer's plan.

## Routing
- triage:engineer: list the tests that call RenderPause, RenderResume and RenderNoSignal by name, with the assertions on their output.
- worker engineer: add the tests in internal/limits/notify and run the configured test command.

## Open issues
None.

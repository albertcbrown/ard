---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found that the exported Closer.Tick method in internal/scanner/stale is never executed by tests. The fix is a test-only change in that package: a test that calls Tick through a controller environment, so only the engineer plans it.

## Routing
- triage:engineer: plan a test in internal/scanner/stale that calls Closer.Tick by name with a controller.Env carrying a logger and resolved config, reusing the existing fakes in stale_test.go.
- worker engineer: add the test and run the configured test command.

## Open issues
None.

---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found that no test in internal/cli calls `NewRoot` by name. Its statements already run under other tests, so the fix is a small test-only change in one package. Only the engineer planner is needed.

## Routing
- triage:engineer: pick what a direct `NewRoot` test should assert (for example the global flags, the version template, the disabled completion command) and give the test command.
- worker engineer: add a unit test in internal/cli that calls `NewRoot`. No production code changes.

## Open issues
None.

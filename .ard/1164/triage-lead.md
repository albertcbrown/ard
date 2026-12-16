---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three exported methods in internal/gitx that no test calls by name: EntryAt, FullVersion and ResetHard. The fix is to add tests only, inside one package, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: choose the test files and cases for the three methods, and the test command to run.
- worker engineer: write the unit tests in internal/gitx.

## Open issues
- Issues #1163 and #1165 also cover internal/gitx. They likely list different methods, but all three may add tests to the same files (for example a test file for local.go), so they could conflict when merged. Landing them one after another, or handling them together, would avoid that.

---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found five places where errcheck flags an unchecked error, all of them in test files in the reaper package. Fixing them is a narrow test-only cleanup with no change in behaviour, so only the engineer planner is needed before the engineer worker makes the change.

## Routing
- triage:engineer: list how each unchecked Close and RemoveAll call in the reaper test files should be handled, and how to confirm the lint and test runs pass.
- worker engineer: test-only edits in one package.

## Open issues
- Issues 1033 and 1034 cover the same kind of finding in other packages. Handling the error returns the same way in all three would keep them consistent.

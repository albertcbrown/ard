---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports that one small unexported helper in the terminal UI package, which picks Unicode or ASCII from the locale variables, never runs under the tests. The fix is a table-driven unit test in that package, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan the test cases (each locale variable, the order they are checked in, empty and non-UTF-8 values) and the test run.
- worker engineer: add the unit test in internal/ui.

## Open issues
- In this checkout the helper has no callers inside internal/ui. The engineer should check whether it is dead code. If it is, deleting it may be a better fix than testing it, and a maintainer may want to choose between the two.
- Issue 843 also reports missing tests in internal/ui, but for different functions. It is not a duplicate. Both may add test files to the same package, so the two branches could touch nearby files.

---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A missing-tests scanner finding: three exported helpers in the executor workspace package have no test that calls them by name. The fix is tests only, inside one package, so the engineer plans it and the engineer worker adds them.

## Routing
- triage:engineer: list the test cases for each of the three helpers in internal/executor/workspace/entries.go, extending the existing entries_test.go.
- worker engineer: add the unit tests; no production code change is expected.

## Open issues
- Issue 1289 is another missing-tests group for the same package and is likely to edit the same test file. Its changes may conflict with this one, so it may be easier to land them one after the other.

---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A missing-tests scanner finding: the exported helper ValidArea in the leaf package internal/triagelevel has no test that calls it by name. The fix is a test-only change in that package with no production code change, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the test file, the cases (each entry of Areas returns true; empty, wrong-case and unknown values return false) and the test run.
- worker engineer: add a table-driven unit test for ValidArea in internal/triagelevel.

## Open issues
- Issue 1328 covers the other three helpers in the same package and its plan creates internal/triagelevel/triagelevel_test.go. Not a duplicate, but whichever pull request lands second will need to add to that file rather than overwrite it, and may need a rebase. A maintainer may prefer to have one worker cover both issues.

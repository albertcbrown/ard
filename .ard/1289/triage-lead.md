---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found that no test calls Workspace.WorkEntries in internal/executor/workspace by name. The fix adds a test inside that one package and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan a test that calls Workspace.WorkEntries by name, probably in internal/executor/workspace/entries_test.go, and covers its untested branches.
- worker engineer: add the test and make sure `make lint test` passes.

## Open issues
- Issue #1288 covers different findings (IsULID, JobSuffix and OwnEntry) in the same package. Both will probably edit entries_test.go, so the two pull requests may need to land one after the other. This is not a duplicate.

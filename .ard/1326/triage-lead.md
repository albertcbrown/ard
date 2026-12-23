---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports that one exported method of the GitHub fake already runs under the tests, but no test calls it by name. The fix is a small test in the fake package with no code change, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the test file and the cases that call the method directly, and the test command.
- worker engineer: add the test.

## Open issues
- Open issue 1279 plans to edit internal/github/fake/fake.go. This change should touch only a test file in that package, so the overlap is small. If 1279 changes this method, the new test may need updating.

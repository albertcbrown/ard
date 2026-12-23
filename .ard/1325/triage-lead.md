---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports that the exported `TriageOf` in the closeout package has no test that calls it by name. The fix is a unit test in that package with no change to production code, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the test file (probably the existing `internal/closeout/network_test.go` or a sibling) and list the cases: no records, a newest done engineer record chosen over older ones, records from other roles or outcomes ignored, and an error from the store.
- worker engineer: add the unit test and run `make lint test`.

## Open issues
- Open issue #1318 also edits test files in `internal/closeout`. Put the new test in its own file so the two pull requests do not conflict.

---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found that the one-line accessor DB.Name in the scannerdb package never runs under the tests. The fix is a small unit test in the package's existing db_test.go and needs no change to production code, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the test to add (open a scanner DB, assert Name returns the scanner name) and the coverage command that checks it.
- worker engineer: add the test to internal/state/scannerdb/db_test.go.

## Open issues
None.

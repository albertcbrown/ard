---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A missing-tests scanner finding: two exported functions in internal/scanner (SyntheticOpen and FirstLine) have no test that calls them by name. The fix is adding unit tests within one package, with no behaviour change, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the test file(s) and cases for SyntheticOpen (needs a Store fake) and FirstLine, plus the test run.
- worker engineer: add the tests to the internal/scanner package.

## Open issues
- Open issue #1251 also plans changes to internal/scanner/pipeline.go and internal/scanner/pipeline_test.go. Put the new tests in their own test file so the two changes are less likely to conflict.

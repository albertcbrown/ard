---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three exported methods in internal/state with no test that calls them: Store.ScannerJobs, Tokens.Counted and Store.CloseoutsOf. The fix adds tests in that one package and does not change behaviour, so it needs only an engineer plan and the engineer worker.

## Routing
- triage:engineer: plan the test cases for the three methods and the test run.
- worker engineer: add unit tests in internal/state; no production code change expected.

## Open issues
- Issue #822 has the same scanner group (internal/state) and probably holds other findings, because the group size is 3. Its tests may go into the same test files, so the two pull requests could conflict. They can be merged one after the other.

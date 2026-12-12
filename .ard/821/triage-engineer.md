---
role: engineer
status: done
attempt: 1
---
Adds unit tests for the three uncovered methods in internal/state: Tokens.Counted, Store.CloseoutsOf and Store.ScannerJobs. There is no production code change. Size S to M, risk low.

## Open issues
- Another open issue covers the same package and may edit the same test files, so the two pull requests could conflict.

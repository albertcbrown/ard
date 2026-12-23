---
role: engineer
status: done
attempt: 1
---
Adds a table-driven unit test for the exported `TriageOf` in a new file, `internal/closeout/triageof_test.go`. It covers no records, newest-wins, ignored roles and outcomes, a store error and a malformed record. There is no production change. Size S, risk low.

## Open issues
- Open issue #1318 also edits tests in `internal/closeout`; the new file is separate, so the two should not conflict.

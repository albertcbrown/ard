---
role: engineer
status: done
attempt: 1
---
Adds table-driven tests for the three uncovered helpers (IsULID, JobSuffix, OwnEntry) to the existing entries_test.go in the workspace package, with no production change. Size S, risk low.

## Open issues
- Issue 1289 targets the same package and may edit the same test file, so the two changes may conflict. Landing them one after the other avoids this.

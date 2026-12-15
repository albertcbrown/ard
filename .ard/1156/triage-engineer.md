---
role: engineer
status: done
attempt: 1
---
Adds a table-driven test that calls the credential-path check directly, and a test that makes the guard error return its message through the source-file reader. The change is tests only, in one package. Size S, risk low.

## Open issues
- Issues 1146 and 1134 also edit test files in this package. The plan puts the new tests in codepath_test.go and unit_test.go to avoid conflicts.

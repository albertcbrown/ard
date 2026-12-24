---
role: engineer
status: done
attempt: 1
---
Adds a table-driven test for ValidArea in a new test file in internal/triagelevel, with no production code changes. Size S, risk low.

## Open issues
- #1328 plans a different test file in the same package, so I used a separate file name to avoid a merge conflict. A maintainer may still prefer one worker for both.

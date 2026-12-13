---
role: engineer
status: done
attempt: 1
---
Handles the three unchecked Close errors in the costs package's test file. Two cleanups report the error through the test and one deliberate close discards it explicitly. Size S, risk low.

## Open issues
- The store is closed twice in one test (once deliberately, once by the cleanup). The plan covers this, but the worker should check that the second close does not return an error.

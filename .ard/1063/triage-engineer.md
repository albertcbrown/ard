---
role: engineer
status: done
attempt: 1
---
Replaces each unchecked Close and Chmod call in internal/state and its tests with an explicit discard, and checks the error in one test where a store is closed and then reopened. Size S, risk low.

## Open issues
- The sibling lint issues for the scannerdb and sqlitex subpackages should use the same `_ = x.Close()` idiom.

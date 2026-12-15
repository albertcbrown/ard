---
role: engineer
status: done
attempt: 1
---
Adds three small unit tests in the existing mirror test files, covering Mirror.Drop, Staleness.LastPoll and StaleAfter by name. No production code changes. Size S, risk low.

## Open issues
- Another open issue plans edits to internal/mirror/mirror.go. If it lands first and changes Drop, the new test may need a small edit.

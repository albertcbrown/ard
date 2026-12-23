---
role: engineer
status: done
attempt: 1
---
Adds a table-style test in the fake package's existing test file that calls the PeekBlockedBy method directly, with no production code change. Size S, risk low.

## Open issues
- Open issues 1279 and 1269 plan to edit the same fake.go. If either changes this method's behaviour, the new test may need updating.

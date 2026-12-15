---
role: engineer
status: done
attempt: 1
---
Replaces the suppressed deferred transaction rollback in the scanner database package with an explicit discard of its error, removing the directive. Size S, risk low.

## Open issues
- The same pattern is fixed in the state and sqlitex packages by separate issues; this plan uses the same idiom and touches only its own package.

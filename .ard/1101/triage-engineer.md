---
role: engineer
status: done
attempt: 1
---
Replaces the nolint-suppressed deferred rollback in the migration apply function with an explicit discard of the error, then removes the directive. Size S, risk low.

## Open issues
None.

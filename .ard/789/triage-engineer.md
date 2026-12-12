---
role: engineer
status: done
attempt: 1
---
Replaces the two unchecked deferred file closes in the kimi adapter's test helpers with closes that explicitly discard the error. Size S, risk low, since only test files change.

## Open issues
None.

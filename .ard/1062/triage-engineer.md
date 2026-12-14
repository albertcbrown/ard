---
role: engineer
status: done
attempt: 1
---
Fixes the two errcheck findings in internal/snapshot test files: the store Close in a cleanup now reports its error through the test, and the Sscanf result in a helper is explicitly discarded. Size S, risk low.

## Open issues
None.

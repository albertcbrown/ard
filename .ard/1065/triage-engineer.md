---
role: engineer
status: done
attempt: 1
---
Plans a fix for the unchecked Close errors in the sqlitex package: explicitly discard them on error paths, check the one after a successful read, and handle them in tests. Size S, risk low.

## Open issues
None.

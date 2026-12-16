---
role: engineer
status: done
attempt: 1
---
Rewrites the two raw invisible characters (zero-width space and right-to-left override) on one test line in the committer package as escape sequences, so the test input stays byte-identical and the lint finding clears. Size S, risk low.

## Open issues
None.

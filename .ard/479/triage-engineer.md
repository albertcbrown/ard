---
role: engineer
status: done
attempt: 1
---
Splits the exported UntrustedHeader constant out of the const block in internal/agentjob/snapshot.go and gives it a doc comment. The unexported size limits stay in the block. Size S, risk low, since only a comment and a declaration split change.

## Open issues
None.

---
role: engineer
status: done
attempt: 1
---
Makes the thirteen unchecked Close and RemoveAll calls in internal/worker explicit discards, with no behaviour change. The plan has eight steps and relies on the existing tests plus a lint run. Size S, risk low.

## Open issues
- The two RemoveAll sites reassign the temp path after the defer, so the plan copies it first to keep the original path.
- Issue 1071 may edit the same files, so the pull requests could conflict textually.

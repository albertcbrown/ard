---
role: engineer
status: done
attempt: 1
---
Replaces the six deferred transaction rollbacks that carry an errcheck suppression in the state package with an explicit discard of the error, and removes the directives. Size S, risk low.

## Open issues
- Issue 1063 edits other lines in the same two files with the same idiom; a rebase may be needed but there should be no conflict.

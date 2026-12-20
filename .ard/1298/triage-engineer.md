---
role: engineer
status: done
attempt: 1
---
Raises the pymdown-extensions lower bound to 14.0.1 in the docs site requirements and refreshes the adjacent comment. The plan has two steps, checked with the strict docs build. Size S, risk low.

## Open issues
- The requirement is an open lower bound, so the scanner will report every new release. A maintainer may want to decide whether that is the intended policy.
- Issue 1297 edits the same file, so whichever lands second needs a rebase.

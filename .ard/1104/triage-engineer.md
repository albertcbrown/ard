---
role: engineer
status: done
attempt: 1
---
Rewrites one negated boolean in a config test using De Morgan's law so the linter stops flagging it. The change is a single line with no behaviour change. Size S, risk low.

## Open issues
- The sibling lint issue for internal/config may edit the same file, so the two branches could conflict.

---
role: engineer
status: done
attempt: 1
---
Plans explicit discards (`_ = x.Close()` and `_ = os.Remove(tmp)`) for the eight unchecked-error sites in internal/scanner, in three source files and three test files. Size S, risk low because no behaviour changes.

## Open issues
None.

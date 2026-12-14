---
role: engineer
status: done
attempt: 1
---
Adds a table test for the unexported openText helper in internal/ui/detail_test.go, covering the not-blocked, waiting and blocked-with-code branches plus sanitising of the code. No production code changes. Size S, risk low.

## Open issues
- #983 and #984 may touch internal/ui test files too; landing them one after another avoids merge conflicts.

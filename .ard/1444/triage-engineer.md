---
role: engineer
status: done
attempt: 1
size: S
risk: low
---
Adds a table-driven unit test, `TestPlanSectionLines`, in `internal/closeout/allow_test.go`. It covers ordinary, duplicate, fenced, CRLF and empty inputs. No production code changes. Size S, risk low.

## Open issues
- Issue #1410 also edits `internal/closeout/allow.go`. If it changes `PlanSectionLines`, whichever change lands second may need to adjust the test.

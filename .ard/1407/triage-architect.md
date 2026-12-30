---
role: architect
status: blocked
attempt: 1
---
No design was written, because this stage builds on test-first stages 1 and 2 and neither is in the checked-out code. The red check needs the plan's test-name section and its parser (#1405). Both gates and the edit guard need the test-engineer stage and the commit it leaves on the branch (#1406).

## Open issues
- Waits on #1405 and #1406 reaching the default branch. Run the architect again after both land, so the gates are designed against the real parser and hand-off.
- The diff budget from #1373 is already merged, with its code in internal/worker/budget.go, so that part of the scope is not a blocker.

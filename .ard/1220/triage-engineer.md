---
role: engineer
status: done
attempt: 1
---
Deletes the two unused declarations in internal/ui (the sort-name array and the viewport reset helper), both confirmed to have no references. Size S, risk low.

## Open issues
- Other open issues touch internal/ui (an ansi dependency bump and a staticcheck cleanup); whichever merges later may need a rebase, though the lines differ.

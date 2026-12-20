---
role: engineer
status: done
attempt: 1
---
Refreshed the plan against current main: it deletes the two unused declarations in internal/ui (the sort-name array in the issue list and the viewport reset helper). Both still have no references. Size S, risk low.

## Open issues
- Another open issue (#1226) names internal/ui files, but not these lines, so a rebase is unlikely to conflict.

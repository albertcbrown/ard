---
role: engineer
status: done
attempt: 1
---
Refreshed against main, the existing plan still holds: it adds the waiting and priority labels and a command center link to the docs landing page, and rewrites the README loop table without a hard-coded count. It also fixes one wrong loop name in the operations page. Size S, risk low.

## Open issues
- The audit calls the issue-list loop "issues", but the code names it `mirror`; the plan follows the code and also fixes that word in docs/site/operations.md, one line outside the two named files.
- The loop count may change while the mirror work (#972, #973) is open, so the README avoids a number.

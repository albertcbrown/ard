---
role: engineer
status: done
attempt: 1
---
Refreshed the existing plan against main: it is a docs-only rewrite of the operator operations page covering the four pause sources, where logs go, job slots, the leader lock, the low-disk pause, the full loop names, the daily digest and label sync. The loop list, slot clamp, label sync wiring and nav entries were re-checked and still match, so the plan is unchanged. Size S to M, risk low.

## Open issues
- The CLI help and the proposal list fewer loops than the code accepts; the plan follows the code, and the worker should say so in the PR.
- The worker should re-check loop names and command center keys on main just before writing, in case issues 959 and 963 have merged.

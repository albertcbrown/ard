---
role: engineer
status: done
attempt: 1
---
Plans a docs-only rewrite of the operator operations page: all four pause sources, where logs go, job slots, the leader lock, the low-disk pause, the full loop names, the daily digest and label sync. Each item is mapped to the code that backs it. Size S to M, risk low.

## Open issues
- The audit is right on every item I checked. The only stale source is the `--loops` list in the CLI help and the proposal, which names fewer loops than the code accepts; the plan follows the code.
- The worker must confirm the label sync command is wired before documenting it, and re-check loop names and keys on main in case issues 959 and 963 have merged.

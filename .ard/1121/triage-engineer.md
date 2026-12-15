---
role: engineer
status: done
attempt: 1
---
Refreshes the plan for a serial merge queue against main: ready PRs are ordered by priority and ready time, only the first K (merge.queue_depth, default 1) are updated, and only the head merges. It now also adds merge.head_timeout (default 30m, minimum 5m), which sends a head with stuck checks to the back of its priority level. Size L, risk medium because the merger is the merge gate.

## Open issues
- merge.max_updates_per_tick stays as a deprecated alias of merge.queue_depth (queue_depth wins when both are set); say so if a hard removal is preferred.
- Expect merge conflicts with open work on internal/config and docs/proposal.md (#1110, #1104, #1109).
- The head timeout needs a clock the tests can advance; the worker should reuse the merger's existing time source if there is one.

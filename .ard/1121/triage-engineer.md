---
role: engineer
status: done
attempt: 1
---
Plans a serial merge queue in the merger: ready PRs are ordered by priority and ready time, only the first K (merge.queue_depth, default 1) are updated, and only the head merges. It also adds queue-position logging and display in the command center, and updates the docs. Size L, risk medium because the merger is the merge gate.

## Open issues
- The plan keeps merge.max_updates_per_tick as a deprecated alias of merge.queue_depth (queue_depth wins when both are set). Maintainers who prefer a hard removal should say so.
- Expect merge conflicts with open work on internal/config and docs/proposal.md (#1110, #1104, #1109).
- The command center display needs a new queue field on the merger's tick outcome and the snapshot views; the worker should check the snapshot code path first.

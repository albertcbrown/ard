---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Replaces the merger's update-everything, merge-whichever-is-green-first behaviour with a serial merge queue. Only the head PR (or the first K PRs) is updated, and PRs merge strictly in queue order. The change touches the merger loop and candidates, the config schema (a new merge.queue_depth that replaces or aliases merge.max_updates_per_tick), the command center views and docs/proposal.md. Only the engineer triage role exists, so it plans the whole change.

## Routing
- triage:engineer: implementation steps for queue ordering, head-only update and merge, how the head leaves and rejoins the queue, the queue_depth config key and its migration from max_updates_per_tick, the queue-position log and command center display, docs, and the listed tests (including dry-run).
- worker engineer: code change in internal/merger, internal/config and the command center, with unit tests and doc updates.

## Open issues
- This spans several packages and changes the config schema and user-visible behaviour. The repository has no architect, product-manager or designer triage roles, so the engineer's plan must settle whether max_updates_per_tick is kept as an alias.
- The change edits internal/config and docs/proposal.md, which open issue #1110 and the internal/config lint issues (#1104, #1109) also touch. Expect merge conflicts.
- No edit to .ard/config.yaml is needed: the repository does not set max_updates_per_tick, so the default applies.

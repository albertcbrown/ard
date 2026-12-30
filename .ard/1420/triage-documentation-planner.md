---
role: documentation-planner
status: done
attempt: 1
---
Lists the changes to the proposal and to the site's labels, troubleshooting, overview, triage roles, getting started and command center pages, so they describe triage waiting on blockers as well as the worker start. The README, layout, operations, configuration and keys pages stay as they are.

## Open issues
- The design does not cover the stale closer. It skips issues marked as needing a human but not waiting ones, and a waiting issue keeps its pending label. A scanner issue that waits past the inactivity limit (30 days by default) could be closed as not planned. The engineer or a maintainer should decide whether the closer should skip waiting issues; if so, the stale closer paragraph in the proposal needs that added.
- Other open plans edit the same proposal and site pages, so expect merge overlap.

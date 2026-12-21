---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Part (b), #1172, is now on main (merged in #1320), so this part (c) is no longer blocked. It moves the intake sweep judgement and the fan-in gate into de-duplicated off-tick goroutines, audits ctx handling on the repo-lock and git subprocess paths, and cuts the triage tick timeout from 5m to 30s. It goes to the engineer for planning against main as #1172 left it, then to the engineer worker.

## Routing
- triage:engineer: implementation steps and test plan for the sweep and fan-in changes in internal/triage, the ctx audit in internal/servecmd, internal/wtlock and internal/gitx, the TickTimeout change, and the docs/proposal.md update.
- worker engineer: code change with the new and updated triage tests.

## Open issues
- Only the engineer triage role exists, so no architect or documentation planner is requested. The work spans several packages and adds a short-TTL main-SHA cache on Loop, so the engineer's plan should settle that design itself.
- #1318 has a plan that edits internal/triage/fanin.go, fanin_test.go and gate_test.go, which this change also rewrites. Merges may conflict, and one of the two should be ordered after the other.
- #1319 has a plan that edits internal/gitx/gitx.go and local.go and changes how long git worktree add may run. The repo-lock audit here touches the same package, so check the two plans agree on ctx and timeout handling.
- The existing loop_test.go assertion on a 5m TickTimeout must be updated, not deleted.

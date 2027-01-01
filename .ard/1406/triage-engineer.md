---
role: engineer
status: done
attempt: 1
size: L
risk: medium
---
Refreshed against main after the stage 1 change landed: the existing implementation plan still matches the code, so it is kept as written. It adds a `workers.order` config key, a list form of the lead's worker choice, and a hand-off in which an earlier worker's close-out requests the next role on one branch and one PR. Size L, risk medium because it changes the label state machine and worker close-out.

## Open issues
- Stage 1 touched `internal/closeout` (allow.go, closeout.go, plan_merge.go), `internal/triage/fanin.go` and several docs pages, so the worker should start from current main and expect overlap in those files.
- Stages 3 and 4 (#1407, #1408) build on the same hand-off and will touch the same files.
- Adopting a worker order in this repository's own config stays a maintainer action.

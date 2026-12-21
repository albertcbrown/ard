---
role: engineer
status: done
attempt: 1
---
Moves the intake judgement and the fan-in gate into de-duplicated off-tick goroutines with 2m timeouts, adds a short-TTL main-SHA cache on the loop, audits ctx handling on the git and repo-lock paths, cuts the tick timeout to 30s and updates the proposal. Size L, risk medium because of the new concurrency.

## Open issues
- Other open plans edit the same files: the plan for #1318 and the one for #1269 change `internal/triage/fanin.go` and `fanin_test.go`, and the plan for #1319 changes `internal/gitx/gitx.go` and `local.go`. Merge order should be chosen to limit conflicts.
- A first read found ctx already used on the git subprocess and lock calls, so the audit may need no code change.

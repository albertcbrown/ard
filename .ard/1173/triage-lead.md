---
role: lead
status: blocked
attempt: 1
---
This is part (c) of the three-part split of #1110. It moves the intake sweep and the fan-in gate off the triage tick, audits repo-lock and git subprocess context handling, and cuts the tick timeout to 30s. The request is clear, but its steps build on the mirror candidates and claimed-job re-read from #1172, which is still open. Planning should wait until #1172 lands.

## Routing
None while blocked. Once #1172 has merged, route to:
- triage:engineer: implementation steps and test plan against the code as #1172 leaves it.
- worker engineer: the code change in internal/triage, internal/servecmd, internal/wtlock and internal/gitx, plus the docs/proposal.md update.

## Open issues
- Waits for #1172, which itself follows #1171. Both are open and have no plan yet.
- When this is unblocked, consider adding triage:architect if the off-tick goroutine design or the short-TTL main-SHA cache on Loop turns out to cross more packages than the steps describe. Only engineer triage and worker roles exist today.
- The repo-lock audit may edit internal/gitx. Three open missing-tests issues also cover that package: #1165 has no plan yet, and the plan for #1164 edits test files in internal/gitx. Merges there may conflict.

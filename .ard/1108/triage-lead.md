---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported six staticcheck QF1001 findings in internal/ui, three in production files and three in tests. Each is a local rewrite of a negated boolean expression that keeps the same behaviour and changes no interface, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the six rewrites and confirm that make lint test passes afterwards.
- worker engineer: rewrite the boolean expressions in the six internal/ui files with no change in behaviour.

## Open issues
- Issues 1102 to 1107 fix the same QF1001 rule in other packages. None of them touch internal/ui, so they cannot conflict with this one.

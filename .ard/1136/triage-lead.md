---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported one low-severity staticcheck QF1008 finding: a selector in the scanner package's agent engine constructor names an embedded field it could omit. It is a one-line change in one file with no behaviour change, so only the engineer needs to plan it.

## Routing
- triage:engineer: settle the exact rewrite and the lint and test run.
- worker engineer: one-line simplification in internal/scanner/engine_agent.go.

## Open issues
- Only the right-hand side of the flagged assignment can drop the embedded field name; the left-hand side must still name the field. The engineer should check that AgentDeps does not define its own withDefaults method. If it does, dropping the field name would call a different method, and the finding should be suppressed instead.
- Sibling QF1008 issues for other packages (for example #1134, #1135, #1137, #1138) are separate scanner groups. They are not duplicates.

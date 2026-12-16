---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner flagged a single comparison to a bool constant in the Claude agent's rate-limit parsing. Rewriting it in the simpler negated form is a one-line change with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the one-line rewrite in internal/agent/claude/parse.go and that make lint test passes.
- worker engineer: apply the mechanical lint fix.

## Open issues
- Another open lint issue (#1148, unused code) also covers internal/agent/claude. The two fixes are independent but may touch the same package, so merging them close together could cause a small conflict.

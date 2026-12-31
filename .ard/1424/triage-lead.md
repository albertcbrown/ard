---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found one staticcheck QF1002 quick-fix in the operator key handling in internal/ui/operator.go. The switch there compares one variable against constants, so it can become a tagged switch. Behaviour stays the same, so this needs only the engineer's plan and a worker.

## Routing
- triage:engineer: rewrite the one switch as a tagged switch, then confirm that make lint test passes.
- worker engineer: small refactor in a single file, with no change in behaviour.

## Open issues
- Open issue 1418 also touches internal/ui, but its plan does not name operator.go. Overlap should be small, and a merge conflict, if any, should be trivial.

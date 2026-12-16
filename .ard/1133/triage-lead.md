---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found one staticcheck QF1006 issue in a servecmd test: a polling loop's break check can move into the loop condition. It's a small refactor in one test file, with no change to behaviour or interfaces, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan the loop rewrite in the servecmd serve test and confirm that `make lint test` passes.
- worker engineer: make the one-file test refactor.

## Open issues
- A separate lint issue (#1138, QF1008) also covers internal/servecmd. If both touch the same file, their changes may conflict at merge.

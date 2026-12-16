---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reported that the direct dependency github.com/charmbracelet/x/ansi is one patch release behind. The fix is a patch-level bump in go.mod and go.sum with no expected API change, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm v0.12.1 is the target, list the go.mod/go.sum update and the `make lint test` run.
- worker engineer: dependency upgrade (the worker has network access to fetch the module).

## Open issues
- Issues #1208, #1210, #1211 and #1212 are sibling dependency upgrades that also touch go.mod and go.sum, so their pull requests may conflict and need rebasing when they merge one after another.

---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reported that the direct dependency golang.org/x/sys is one minor release behind (v0.50.0 to v0.51.0 in go.mod). This is a narrow dependency bump with no API change expected, so only the engineer's plan is needed before the worker does the upgrade.

## Routing
- triage:engineer: confirm the target version, the go.mod/go.sum update and the build and test run.
- worker engineer: dependency upgrade in go.mod and go.sum.

## Open issues
- Other open scanner issues (#1208, #1209, #1210, #1212) also edit go.mod and go.sum, so their pull requests may conflict and need rebasing in whatever order they merge.

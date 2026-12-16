---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reports a patch-level upgrade of the doublestar glob library, a direct dependency in go.mod, from v4.10.4 to v4.10.7. It is a narrow change with no API change expected, so only the engineer plans it before the engineer worker makes it.

## Routing
- triage:engineer: confirm the target version, the go.mod and go.sum update, and the build and test run.
- worker engineer: dependency upgrade in go.mod and go.sum.

## Open issues
- Sibling scanner issues 1209 to 1212 also edit go.mod and go.sum, so their pull requests may conflict and need rebasing as each one lands.

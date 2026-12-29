---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reports that the direct dependency charm.land/lipgloss/v2 is one patch release behind: go.mod has v2.1.1 and v2.1.2 is out. This is a patch-level upgrade to go.mod and go.sum with no expected API change, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm v2.1.2 is the target, plan the go.mod and go.sum update, and plan the build and test run (make lint test).
- worker engineer: dependency upgrade. This role has network access, which it needs to fetch the module.

## Open issues
- The scanner marks this as a regression of issue 1098. That issue upgraded the same module to v2.1.1, and this is just the next patch release, not a revert.
- Issues 1356 and 1351 also change go.mod and go.sum, so their pull requests may conflict on go.sum. Merge them one at a time.

---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reports that the direct dependency charm.land/lipgloss/v2 is one patch release behind, at v2.1.0 when v2.1.1 is out. This is a patch-level upgrade in go.mod and go.sum with no expected API change, so it only needs the engineer's plan.

## Routing
- triage:engineer: confirm v2.1.1 is the target, update go.mod and go.sum, and plan the build and test run.
- worker engineer: dependency upgrade. This role has network access, which it needs to fetch the module.

## Open issues
- Issue 1097, which upgrades charm.land/bubbletea/v2, also touches go.mod and go.sum. The two pull requests may conflict on go.sum, so they should be merged one after the other.

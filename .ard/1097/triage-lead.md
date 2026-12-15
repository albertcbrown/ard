---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reported that a direct dependency, the terminal UI library behind the `ard serve` command center, is two minor releases behind. Within the same major version this is a narrow upgrade, so only the engineer needs to plan it before the engineer worker does the bump.

## Routing
- triage:engineer: confirm the target version, check the release notes for changes that affect `internal/ui`, and plan the go.mod/go.sum update and test run.
- worker engineer: dependency upgrade in go.mod/go.sum, with any small code fixes the new minor release needs.

## Open issues
- Issue #1098 upgrades the sibling styling library from the same vendor. The two may have shared transitive dependencies, so a maintainer may want to land them together or one after the other to avoid go.sum conflicts.

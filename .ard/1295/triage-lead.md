---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reports that the direct dependency charm.land/bubbletea/v2 is one minor release behind. This is a narrow dependency upgrade in go.mod and go.sum, used only by the command-center TUI in internal/ui, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the target version, check the v2.3.0 to v2.4.1 release notes for changes that affect internal/ui, and set the test run (make lint test).
- worker engineer: upgrade the dependency and adjust internal/ui if the new release requires it.

## Open issues
- The scanner marks this as a regression of an earlier upgrade issue (1097). The engineer should check whether that upgrade was later reverted or pinned on purpose, for example because of a TUI problem, before bumping the version again.

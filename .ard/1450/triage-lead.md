---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reports that the direct dependency charm.land/bubbletea/v2 is one minor release behind (v2.4.2 to v2.5.0). It is a minor upgrade within the same major version, in go.mod and go.sum. Only the command-center TUI in internal/ui uses it, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the target version and its changelog for any behaviour changes that affect internal/ui, and confirm the test run (make lint test).
- worker engineer: upgrade the dependency in go.mod and go.sum and adjust internal/ui if the new minor release needs it.

## Open issues
- The scanner marks this as a regression of issue 1366, which moved the dependency to v2.4.2. go.mod is still at v2.4.2, so a newer release has come out since then; nothing was reverted.
- This is a minor release rather than a patch release, so the TUI could behave differently. The engineer should check the release notes, and the command center should get a quick manual check after the upgrade.
- No other open ard issue names go.mod or go.sum, so there is no dependency to link.

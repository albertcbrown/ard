---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reports that the direct dependency charm.land/bubbletea/v2 is one patch release behind. This is a narrow patch-level upgrade in go.mod and go.sum, used only by the command-center TUI in internal/ui, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the target version and the test run (make lint test), and check whether the related charm dependency update in #1367 should land alongside it.
- worker engineer: upgrade the dependency in go.mod and go.sum.

## Open issues
- The scanner calls this a regression of an earlier upgrade issue (1295). go.mod is at v2.4.1, which looks like the version that issue moved to, so a newer patch release has most likely come out since then rather than the upgrade being reverted.
- Issue 1367 bumps github.com/charmbracelet/x/ansi, which is in the same dependency family. Both change go.mod and go.sum, so the two pull requests may conflict if they are worked at the same time.

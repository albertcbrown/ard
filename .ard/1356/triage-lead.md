---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner found a newer patch release of the direct dependency github.com/charmbracelet/x/ansi. The fix is a patch-level bump in go.mod and go.sum with no API change, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the target version, what needs fetching (the module from the Go proxy and checksum database) and the test run. Use the same approach as the earlier bump in #1335.
- worker engineer: dependency upgrade in go.mod and go.sum. This role has network access, so it can fetch the module.

## Open issues
- The scanner calls this a regression of #1335. That issue bumped the same module from v0.12.1 to v0.12.2, and go.mod is still at v0.12.2. Upstream has released v0.12.3 since then, so this is a follow-up bump. Nothing was reverted.
- Issue #1355 (lipgloss) and issue #1351 (doublestar) also change go.mod and go.sum. Whichever PR merges later may need a rebase.

---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner found a newer patch release of the direct dependency github.com/charmbracelet/x/ansi, from v0.12.3 to v0.12.4. The fix is a patch-level bump in go.mod and go.sum with no API change, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the target version, what needs fetching (the module from the Go proxy and checksum database) and the test run (make lint test). Follow the approach of the earlier bump in #1356.
- worker engineer: dependency upgrade in go.mod and go.sum. This role has network access, so it can fetch the module.

## Open issues
- The scanner calls this a regression of #1356. That issue bumped the same module to v0.12.3, and go.mod is at v0.12.3 now. Upstream has released v0.12.4 since then, so this is another follow-up bump. Nothing was reverted.
- Other open dependency bumps may also change go.mod and go.sum. Whichever PR merges later may need a rebase.

---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner found a newer patch release of the direct dependency github.com/charmbracelet/x/ansi. The fix is a patch-level bump in go.mod and go.sum with no API change, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the target version, the network inputs (the module fetched through the Go proxy and checksum database) and the test run, following the same approach as the earlier bump in #1209.
- worker engineer: dependency upgrade in go.mod and go.sum. This role has network access, so it can fetch the module.

## Open issues
- The scanner marks this as a regression of #1209. That issue bumped the same module from v0.12.0 to v0.12.1, and go.mod is now at v0.12.1. A new upstream release appeared since then, so this is a follow-up bump and not a reverted fix.
- Other dependency or go.mod changes that are open at the same time may conflict in go.mod and go.sum, so the PR may need a rebase.

---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Part 2 of the mirror work: a new in-memory mirror package and a leader-only poller with delta polls and a periodic full resync, with the command center moved off the old issue cache and onto the mirror. Part 1's conditional-GET support and the delta listing already exist in the GitHub client, so this part can start now. The engineer is the only triage role configured, so it plans the whole change.

## Routing
- triage:engineer: implementation steps and a test plan across the new mirror package, the controller loop, servecmd/snapshot, the UI (loading state, "as of" stamps, goldens) and the config interval change, plus the required updates to docs/proposal.md and docs/layout.md.
- worker engineer: Go code change with unit tests against the fake client and UI goldens.

## Open issues
- The change spans several packages, adds a package, changes the config schema (new mirror interval, deprecated issues interval) and changes user-visible UI. No architect, product-manager, designer or documentation-planner role exists, so the engineer's plan carries that work alone. A maintainer may want to check the plan before approving.
- Detecting deleted and transferred issues during resync is in scope. It fits the non-goal in .ard/PRODUCT.md (Non-goals, renamed or transferred repository) because that non-goal covers the repository moving, not single issues. Here a transferred issue is just dropped from the mirror.
- Several open issues touch the same files and may conflict with this one: internal/servecmd/snapshot.go, internal/ui and docs/proposal.md (for example the budget-keys issue and the log-controls issue).
- Only the UI moves onto the mirror in this part. Loops, write-through and change events stay for later parts.

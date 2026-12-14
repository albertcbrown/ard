---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is the last of the six mirror parts. It adds open PRs, their reviews and their check summaries to the in-memory mirror, sends a wake event to the merger when a PR changes, and moves prwatch onto the mirror so it no longer lists every PR. The earlier parts look like they have landed: `internal/mirror` exists with a poller, events and stale handling, the GitHub client supports ETags, and the loops already import the mirror. So the work can start now, and the engineer plans it.

## Routing
- triage:engineer: plan the PR polling (open-PR listing with an ETag, reviews and checks read again only for PRs that changed, checks polled again while pending), the PR fields stored in `internal/mirror`, the merger wake event, moving `internal/servecmd/prwatch.go` off the full listing, the required tests, and the updates to the prwatch and merger sections of `docs/proposal.md`.
- worker engineer: Go changes in `internal/mirror`, `internal/servecmd` and the merger wake path, with unit tests and the docs edit.

## Open issues
- The change touches several packages and the mirror's stored data, but no architect, product-manager or documentation-planner role exists, so the engineer plans it alone. The owner has already settled the design.
- Reads at merge time must stay live: the merger must still check head SHA, reviews and checks against GitHub directly, not trust the mirror.

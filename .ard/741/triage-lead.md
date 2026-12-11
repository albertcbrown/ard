---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
On the stage-columns view (view 2), enter should open the full-screen issue detail page that other views already use. Esc should then bring back the same issue's card even after snapshot refreshes reorder the cards or move the issue to another stage. The current inline why toggle moves to another key. The change stays inside the TUI package (internal/ui), its tests and goldens, and the proposal doc. Only the engineer triage role exists, so it plans the steps.

## Routing
- triage:engineer: implementation steps for the stage key handler and for saving and restoring the selection by issue number when the detail page closes. It also plans the hint and footer text, the test table, the round-trip tests, golden regeneration and the docs/proposal.md update.
- worker engineer: Go code change in internal/ui with unit tests and doc update; verified with make lint test.

## Open issues
- This is a user-visible key-binding change. No product-manager, designer or documentation-planner triage role exists, so the engineer plan must cover the hint and footer wording and the docs sentence.
- The issue leaves one decision to the owner, made in #743: move the inline why line to the w key or drop it. Until then the plan keeps it on w. A maintainer should confirm this, or say to remove it, before or during review.
- The issue says it depends on #740 for naming only (help, footer and docs wording) and has no code dependency. If #740 has not landed, the docs sentence goes in the existing keys paragraph of docs/proposal.md.

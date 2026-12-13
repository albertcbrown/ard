---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This changes the Merge · CI cards in the command center's Agents view to use the same card row as the other columns. The cards will also show the linked issue number next to the PR number. To support that, the snapshot's PR hold record gains the linked issue and its title. The issue says it waits on #782, but that work is already on main, so it can start now; it goes to the engineer for a plan and to the engineer worker.

## Routing
- triage:engineer: plan the new PR-hold fields and where they get filled from the merger's existing PR-to-issue link. Also plan the card layout across the width bands, the enter and o keys, the tests and goldens, and the docs/proposal.md update.
- worker engineer: changes to internal/snapshot and internal/ui with unit tests, golden updates and the docs edit.

## Open issues
- Only one triage planner role (engineer) exists, so the planning for the visible behaviour change, the snapshot field change and the docs all falls to it.
- Many other open command-center issues (the page-specific help series) also edit internal/ui and docs/proposal.md, so merge conflicts with them are likely.

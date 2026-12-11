---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This redesigns the issue cards in the command center's view 2 so each card gives a meta row (ref, worker, status, cost) and then the title, using one to four lines depending on the column width. The change is limited to the TUI rendering in internal/ui (stages.go and its tests and goldens) and to docs/proposal.md, so the engineer can plan it directly.

## Routing
- triage:engineer: plan the per-column field widths, the four width bands, the new pure card-row function, the cost source for waiting and blocked cards, the table, alignment and selection tests, the golden regeneration (including a new 200x60 golden) and the docs/proposal.md update.
- worker engineer: Go change in internal/ui with unit tests, regenerated goldens and a docs update.

## Open issues
- The issue leaves one decision to the owner: drop the progress bar and ETA line from cards entirely, or keep a dim elapsed/ETA line for running cards in the 2- to 4-line bands. The plan should pick one and say which, so the owner can confirm at plan approval.
- The issue depends on #740 for the view's new name only. It also touches the same functions as #741, so expect small merge conflicts if either lands first.
- Only triage:engineer exists among the triage roles. A product-manager or designer review of this user-visible layout change is not available, so the owner's plan approval covers that.

---
role: engineer
status: done
attempt: 1
---
Rewrites the view-2 card renderer in internal/ui/stages.go so each card shows a meta row (ref, worker, status, cost) and the title, in one to four lines chosen from each column's own field widths. It also adds cost for waiting and blocked cards, new tests, regenerated goldens plus a 200x60 one, and a docs/proposal.md update. Size M to L, risk low.

## Open issues
- The plan drops the progress bar and ETA line from cards (the Dashboard and detail page keep them). The owner should confirm, or ask for a dim elapsed/ETA row in the 2- to 4-line bands.
- #741 edits the same functions for the why line, so expect small merge conflicts.

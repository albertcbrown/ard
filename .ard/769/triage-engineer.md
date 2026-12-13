---
role: engineer
status: done
attempt: 1
---
Rechecked the existing plan against current main and kept it: it adds a capped per-item waiting list from the pool through the snapshot, then draws one pending card per waiting issue or PR in view 2 in place of the grouped queued card, with running and pending counts in the column titles. Size M to L, risk low to medium.

## Open issues
- The pool's limited and budget refusals do not store the candidate number today, so step 1 extends the pool's stats types; the existing counts used by the Dashboard and ETA stay as they are.
- Blue is already the pending mark in `markStyle`, so no colour conflict was found.
- #763's Intake split is already in `stages.go`; the plan builds on it.

---
role: engineer
status: done
attempt: 1
---
View 2 now draws one card per waiting issue or PR instead of the grouped `queued xN` card. The pool and snapshot expose a capped per-item waiting list; the existing counts used by the Dashboard and ETA code are unchanged.

## Changes
- `internal/pool/stats.go`: new `WaitItem`; `RoleWait.Items` and `Refusal.Items` list waiting candidates in pool order (priority, then oldest). Refusals now remember their candidate.
- `internal/snapshot/snapshot.go`: `Waiting.Items []WaitingItem` and `More`, capped at 50 per entry; scanner and synthetic numbers are skipped; PRs for review class, issues otherwise.
- `internal/ui/stages.go`: pending `~` cards (`pending 1st`, `pending · limit`, `pending · budget`, `waited <t>` before the title, `+N more` card) in Work, Review or Triage; Work and Review titles show `(R running · P pending)`; status cap 14 to 16 cells.
- Tests and goldens: new pool, snapshot and UI tests; the four `stages-*-busy` goldens regenerated.
- `docs/proposal.md`: view-2 description updated (cards, colours, caps, band widths).

## Testing
`go vet ./...` and `go test ./...` pass. Added `TestWaitingItemsOrder`, `TestPoolWaitingItems` and `TestStagesPendingCards`; adjusted `TestCardRows`, `TestStagesBands` and `TestBuildStagesRolePrefix` for the wider status cap and the new placement.

## Open issues
- Triage-class waits now sit in the Intake Triage box (they were in Work before).
- Waited time is shown in the card title, not the status, to keep the status within its cap. The Intake Triage title keeps its plain count; only Work and Review show running/pending counts.
- Mark colours were already green, blue and red, so no colour change was needed. Narrow strip counts include pending cards since they are cards.

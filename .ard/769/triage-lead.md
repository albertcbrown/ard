---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This replaces the grouped per-role queued card in the command center's view 2 with one card per waiting issue or PR. To do that, the snapshot gains a capped per-item waiting list, and the existing counts stay as they are for the Dashboard and ETA code. The request is clear and only one triage planner exists, so the engineer plans the snapshot, UI, golden and docs changes and the engineer worker implements them.

## Routing
- triage:engineer: plan the per-item waiting list in internal/snapshot (pool order, cap), the card and column-title changes in internal/ui/stages.go with the existing mark colours, the stages-* goldens at all four sizes, and the docs/proposal.md view-2 update.
- worker engineer: Go change across internal/snapshot and internal/ui, with table tests, goldens and the docs edit in one PR.

## Open issues
- The issue says it depends on #763 because both change internal/ui/stages.go. #763's triage, worker and approving review files are all present, and a recent main commit splits Intake in view 2, which looks like #763's change. Routing therefore goes ahead as done. If #763 has not actually merged, the controller's blocked-by link should hold this issue until it does.
- The issue's title says "Agents" but its body describes the stage columns (Triage, Work, Review) of the Issues view. The planner should target the stage-columns view.
- The issue gives pending the blue mark. The planner should check that blue does not already mean something else in markStyle (internal/ui/masterdetail.go).

---
role: engineer
status: done
attempt: 1
---
Splits the Intake column of the stages view into Scanners over Triage, puts "Waiting on you" first, and adds cross-section j/k navigation and the `n` run-now key on intake cards. Main has since been merged in; this round resolves the conflicts.

## Changes
- internal/ui/stages.go: column reorder, Scanners/Triage sections with split heights, narrow strip, pending-issue cards, `n` handling.
- internal/ui/keys.go, view.go: `n` on intake cards; footer and help text. The `n run now` footer hint now shows only when Intake has a card.
- internal/ui/stages_test.go: tests for placement, heights, navigation, order and run-now.
- internal/ui/testdata/stages-*.golden: regenerated.
- docs/proposal.md: view-2 description.

## Testing
Ran `go test ./...`; all pass. Goldens regenerated with `go test ./internal/ui/ -update` after the merge.

## Conflicts
- internal/ui/keys.go: kept both sides, the `n` stage run-now case and main's `R` reload key.
- internal/ui/testdata/stages-{120x40,160x45,200x60}-busy.golden: the conflict was in the footer line; regenerated, so it carries main's `R reload` and this branch's layout.

## Review findings
- internal/ui/view.go:210: fixed, the `n run now` footer hint now requires at least one intake card.
- internal/ui/stages.go:304: not changed, the review marked it optional; the Triage wake path is tested at the command level.

## Open issues
None.

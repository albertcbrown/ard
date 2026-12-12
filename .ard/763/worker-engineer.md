---
role: engineer
status: done
attempt: 1
---
Reorders view 2 so Waiting on you is the first column, and splits Intake into stacked Scanners and Triage boxes. Each box has its own count and countdown, and the heights adapt to the card counts.

## Changes
- `internal/ui/stages.go`: constants and names reordered (You, Intake, Work, ...). `stageCol` gains `Split`, `ScanCountdown` and `TriageCountdown`. Intake cards are built Scanners first, then Triage, as one list, so `j/k` crosses the sections. Unclaimed `ard:pending` issues become cards: scanner-filed ones in Scanners, the rest in Triage. A running label counts as a claim. Scanner cards show the bare scanner name. `intakeHeights` gives each box at least 3 rows and splits the rest by card count. The narrow strip shows `Scan` and `Triage` as separate entries and draws the focused section. `colBox` is refactored into a shared `sectionBox`.
- `internal/ui/keys.go`, `stages.go`: `n` in view 2 asks to run the scanner on a Scanners card, and wakes the `triage` loop on a Triage card. It does nothing elsewhere or without run-now support.
- `internal/ui/view.go`: the view-2 footer shows `n run now` on the Intake column.
- `docs/proposal.md`: the view-2 description is updated.
- Tests and the `stages-*` goldens, regenerated.

## Testing
`go test ./internal/ui ./internal/snapshot ./internal/labels` passes. A full `go test ./...` timed out at my 2-minute shell limit, so I did not run it to completion. Updated the tests for the new column order (keys, breakpoints, role prefix). Added `TestStageOfIntakeSplit`, `TestIntakeCardPlacement`, `TestIntakeHeights`, `TestIntakeJKCrossesSections`, `TestColumnOrder` and `TestRunNowOnIntake`. Goldens were checked by eye at 80x24 and 120x40.

## Open issues
- The footer text may conflict with #743, which is not merged. Whichever lands second must rebase.
- There is no separate help screen text for view 2 in the repo, so only the footer changed.
- I did not run `make lint`: the Makefile has no such target. I ran `gofmt` and `go vet` on the package.
- The narrow-strip hint now reads `←/→ switch stage`, because the old `h/l` text did not match the keys.
- Queued triage slot cards still land in Work, as before.

---
role: engineer
status: done
attempt: 1
---
Redraws the view-2 issue cards as a meta row (`#n  worker  status  cost`) plus the title, in one to four rows chosen from each column's own field widths, and shows cost on waiting and blocked cards too.

## Changes
- `internal/ui/stages.go`: `stageCard` gets `Worker` (bare role) and `Cost` for every card (issue total, else live cost); new `fieldWidths`, `colWidths` and pure `cardRows` with the four bands; `cardLines`/`colLines` use them (selStyle in the 1-row band, no blank line between 1-row cards, `why:` cut to W). The progress bar, `bar` and `Progress` are removed.
- `internal/ui/stages_test.go`: `TestCardRows`, `TestCardAlignment`, `TestCardSelection`, `TestCardCost`, `TestStagesBands`; golden list gains 200x60 (busy).
- `internal/ui/testdata`: regenerated 120x40 and 160x45 busy goldens, new `stages-200x60-busy.golden`.
- `docs/proposal.md`: new view-2 bullet describing the row format, bands, thresholds and that ETA/progress live on the Dashboard and detail page.

## Testing
`go test ./internal/ui ./internal/snapshot` pass; `go vet ./internal/ui` clean. `make lint` stops on a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a file I did not touch. The full `go test ./...` run timed out here at 2 minutes, so it is not confirmed.

## Open issues
- Thresholds follow the plan's formulas on the column's actual widths. The worst-case values are 63, 51 and 37, not the issue's 63, 49 and 29. The busy fixture's short fields mean 120x40 gets 1-row cards and 160x45 gets 3-row ones. The 4-row band is covered in `TestCardRows`.
- The 80x24 and idle goldens are unchanged: they show an empty column.
- Progress and ETA are dropped from cards (the default in the plan); the owner should confirm.
- The `ETA` field on `stageCard` is kept because an existing test reads it.

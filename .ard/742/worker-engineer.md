---
role: engineer
status: done
attempt: 1
---
Redraws the stage-column cards in the command center as a `#n worker status cost` row plus a title, with four width bands that adapt to the column. Waiting and blocked cards now show cost, and the card progress bar and ETA are gone (the Dashboard and detail page keep them).

## Changes
- `internal/ui/stages.go`: card data (`Worker`, `Cost`), `colWidths`, `cardRows` and `cardLines` for the four bands, with the cursor and selection style kept in every band.
- `internal/ui/stages_test.go`: tests for rows, alignment, selection, cost and bands.
- `internal/ui/testdata/stages-*.golden`: regenerated, plus a new 200x60 busy golden.
- `docs/proposal.md`: the view-2 bullet describes the new card format and bands.

## Conflicts
- `docs/proposal.md`: main added a view-3 Log tab bullet where this branch rewrote the view-2 bullet. Kept both: this branch's view-2 bullet, then main's view-3 bullet. No markers remain.

## Testing
After the merge, `go build ./...` and `go test ./internal/ui` pass. I did not run the full `make lint test`.

## Open issues
- Two low-severity review notes were left as they were: a dead `costEnd` assignment in `TestCardAlignment`, and `Elapsed`/`ETA` fields still filled on cards.

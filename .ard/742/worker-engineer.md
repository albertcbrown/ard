---
role: engineer
status: done
attempt: 1
---
Redraws the stage-column cards in the command center as a `#n worker status cost` row plus a title, with four width bands that adapt to the column. Waiting and blocked cards now show cost, and the card progress bar and ETA are gone (the Dashboard and detail page keep them).

## Changes
- `internal/ui/stages.go`: card data (`Worker`, `Cost`), `colWidths`, `cardRows` and `cardLines` for the four bands, with the cursor and selection style kept in every band.
- `internal/ui/stages_test.go`: tests for rows, alignment, selection, cost and bands, next to main's new enter, why and esc tests.
- `internal/ui/testdata/stages-*.golden`: regenerated, plus a new 200x60 busy golden.
- `docs/proposal.md`: the view-2 paragraph describes the new card format and bands, and keeps main's text on the Issues name, keys, PR holds and layout widths.

## Conflicts
- `docs/proposal.md`: merged the two view-2 bullets into one, using main's "Issues" name and its sentences on keys, PR holds and layout, followed by this change's card description.
- `internal/ui/stages_test.go`: both sides added tests, so I kept both sets and re-closed the functions that git had interleaved.
- `internal/ui/testdata/stages-120x40-busy.golden` and `stages-160x45-busy.golden`: regenerated with `go test ./internal/ui -update` after the merge.

## Testing
`go test ./internal/ui` passes after the merge, with no conflict markers left. `gofmt` reports no issues. I did not run the full `make lint test`.

## Open issues
None.

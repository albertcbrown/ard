---
role: engineer
status: done
attempt: 1
---
Redraws the view 2 (Issues) stage-column cards as `#n worker status cost` plus title, in four bands chosen by column width, with cost on waiting and blocked cards and the docs updated. This round removes the stray backup file from the pull request.

## Changes
- `internal/ui/stages.go`: card data (worker, cost), per-column field widths, `cardRows` with 1 to 4 line bands, selection highlight, `why:` row.
- `internal/ui/stages_test.go` and `internal/ui/testdata/stages-*.golden`: new table, alignment, selection and cost tests; goldens regenerated, new 200x60 busy golden.
- `docs/proposal.md`: view 2 description updated.
- `docs/proposal.md-e`: deleted (stray macOS `sed -i` backup).

## Testing
No code changed this round. The reviewer reported `go test ./internal/ui` passing and lint clean. I did not rerun them.

## Review findings
- docs/proposal.md-e: fixed: file deleted.

## Open issues
None.

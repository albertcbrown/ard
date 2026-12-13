---
role: engineer
status: done
attempt: 1
---
Shows the issue refresh label (`issues ↻ 5m · 2m ago`) at the right end of header row 2 on view 6 (Issue list), following the owner's placement decision, so the age and interval of the issue list are visible.

## Changes
- `internal/ui/refresh.go` (new): pure `refreshLabel` with full, short and age-only forms, `refreshing…`, `not yet`, `stale` (past 2x interval), ASCII `~`/`...`, and an unwired-loop form without `↻`. `refreshInputs` reads `intervals.issues` and the `issues` tick (last good `End`, else `OpenAsOf`) from the snapshot; time is `TakenAt`.
- `internal/ui/header.go`, `view.go`: `header2` takes candidate labels and picks the first that fits; dim, or warn colour when stale. Only view 6 passes any, and none below 40 columns.
- `internal/ui/testdata/issuelist-*.golden`: regenerated (row 2 only).
- `docs/proposal.md`: command-center paragraph and view 6 bullet describe the label.
- `internal/ui/refresh_test.go` (new): table tests, header width tests, snapshot-input cases.

## Testing
`go test ./...` passes and `go vet ./internal/ui` is clean. `make lint test` timed out in this sandbox (2 min), so the lint step was not run in full. Goldens for stages and dashboard are unchanged.

## Open issues
- Row 2 has room for the full label even at 79 columns (the brand is on row 1), so the short form first appears around 50 columns; the test checks 50, not 79.
- View 6's title line still shows its own "as of" time, so two freshness hints appear.
- View 1 is unchanged; a maintainer should say whether it should show the label.

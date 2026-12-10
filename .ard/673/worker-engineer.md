---
role: engineer
status: done
attempt: 1
---
Adds view 4 (timeline) of the TUI: three width-based layouts, an ASCII glyph fallback, and `j`/`k`/`enter`/`esc` navigation of the Not-workable items with an explanation line. This round merges main, which added the full-screen issue detail.

## Changes
- internal/ui/timeline.go and tests/goldens: view 4 rendering at three sizes, idle and busy fixtures.
- internal/ui/keys.go, model.go: key handling and model fields for view 4, merged with main's detail handling.

## Conflicts
- internal/ui/keys.go: kept both blocks. The detail-open block comes first and swallows keys while the detail is open; the view-4 block follows.
- internal/ui/model.go: kept both sets of fields (`tlSel`, `tlWhy`, `env` and the detail fields); dropped the unused `focusDetail` that main removed.

## Testing
No conflict markers remain. `go build ./...` and `go test ./internal/ui` pass.

## Open issues
None.

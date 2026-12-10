---
role: engineer
status: done
attempt: 1
---
Adds view 1, the dashboard grid, to the `ard serve` UI: a pure renderer with wide (140+), two-column (100-139) and narrow (<100) layouts, status marks that never rely on colour alone, an ASCII fallback for non-UTF-8 locales, and j/k/enter selection over the rows the Issues panel shows.

## Changes
- `internal/ui/dashboard.go` (new): `renderDashboard`, box/column helpers, `markFor` (`!` red, `?` yellow, `~` blue, `●` green, `+` dim, each with a reason text), countdown bars (`tickBar`, `due` in yellow when past due), `asciiOnly`, and the panels (Issues, detail, Running, Jobs, Budget & limits, Next tick, Recent events).
- `internal/ui/view.go`: `Render` dispatches view 1 to the dashboard; other views keep the shared body.
- `internal/ui/model.go`: `detail` and `ascii` fields (`ascii` set once in `New`, so `Render` stays pure); `viewNames` now reads Dashboard, Pods, Master-detail, Timeline, Calm.
- `internal/ui/keys.go`: selection, `a` and `o` index the dashboard rows on view 1 (`issueNumbers`); `enter` expands the detail panel, `esc` closes it.
- `internal/ui/dashboard_test.go` and 6 goldens: idle and busy at 80x24, 120x40, 160x45, plus tests for breakpoints, marks, ASCII, keys, hostile text, tiny sizes and the bars.
- `docs/proposal.md`: one paragraph on the dashboard.

## Testing
`go vet ./internal/ui` and `go test ./internal/ui` pass, including the existing goldens, which are unchanged. A full `go test ./...` timed out here and was not completed. The goldens were generated with `-update` and read through.

## Open issues
- `viewNames` was renamed to match the other slices' numbering (Dashboard 1, Calm 5); the names for views 2 and 3 are unchanged. A maintainer should confirm against the epic.
- The Issues panel has no section headings (rows are grouped by order and mark only); the Recent events panel and footer hints `W`, `/` and `l` are display only.
- The shared two-line frame header is used instead of the target frames' own status line.
- The approve confirmation still uses the shared body.

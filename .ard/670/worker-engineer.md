---
role: engineer
status: done
attempt: 1
---
Adds the dashboard view (view 1): a bordered-panel renderer with wide, two-column and narrow layouts, issue marks with text reasons, countdown bars, an ASCII fallback and an in-view detail expansion. This round merges main, which added a separate full-screen issue detail.

## Changes
- internal/ui/dashboard.go, dashboard_test.go and golden files: the dashboard renderer and its tests.
- internal/ui/view.go, model.go: dispatch view 1 to the dashboard; view names reconciled.
- internal/ui/keys.go: j/k select over the dashboard rows; enter on view 1 expands the detail panel, esc collapses it.
- docs: short paragraph on the dashboard and its breakpoints.

## Conflicts
- internal/ui/keys.go: both sides added an `enter` case. Kept one: on view 1 it expands the dashboard panel; on other views it calls main's openDetail (full-screen detail). Dropped a stale reference to a `focusDetail` field that no longer exists.
- internal/ui/model.go (merged cleanly, but a duplicate `detail` field resulted): renamed the dashboard's field to `expand` in model.go, dashboard.go and dashboard_test.go, so main's full-screen `detail` keeps its meaning.

## Testing
Ran `go vet ./internal/ui` and `go test ./internal/ui`; both pass. Did not run the full `make lint test`.

## Open issues
- On view 1, enter expands the panel rather than opening main's full-screen detail; a maintainer may prefer the full-screen detail there too.

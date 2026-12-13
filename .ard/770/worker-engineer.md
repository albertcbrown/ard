---
role: engineer
status: done
attempt: 1
---
Adds a view-1-only help (Move, Look, Change the issue, Run, Other) listing exactly the keys that work on the Dashboard, plus a matching dashboard footer ending in `? all keys`. This round resolves the merge of main into the branch.

## Changes
- internal/ui/help.go: `dashHelp()` and the view 1 case in `helpFor`; the config help (`configHelp`, `viewConfig`) from main is kept.
- internal/ui/view.go, keys and tests, goldens: the dashboard footer and help goldens and tests, as before.
- docs/proposal.md: view 1 help and footer wording; the Filter group is left out until #744 and #780 add keys.

## Testing
`go build ./...` and `go test ./internal/ui` pass after the merge. I did not rerun the full `make fmt lint test`.

## Conflicts
- docs/proposal.md: kept main's text for the observability bullet and for the config-screen sentence. I re-applied this branch's "view 1 or view 2" help sentence on top of it.
- internal/ui/help.go: kept main's `viewConfig` and `configHelp`. `helpFor` is now a switch with cases for config, view 1 and view 2.

## Open issues
None.

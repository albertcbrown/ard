---
role: engineer
status: done
attempt: 1
---
Renames command-center view 2 from "Pods" to "Issues", so the header reads `[2 Issues]` and no longer suggests job slots. Help now lists the five view names, and the design doc has a view-2 bullet.

## Changes
- `internal/ui/model.go`: `viewNames[1]` is now "Issues".
- `internal/ui/view.go`: help adds a line naming views 1-5 under the Views row.
- `internal/ui/stages.go`: comments say "view 2 (Issues)"; identifiers are unchanged.
- `internal/ui/ui_test.go`: new `TestHeaderViewNames` (views 1-5 at three sizes, literal labels) and `TestHelpNamesViews`.
- `docs/proposal.md`: new "Command center, view 2 (Issues)" bullet after the view-1 bullet.
- Goldens: line 1 of the six `stages-*` files and the 80x24, 120x40 and 200x60 help files regenerated. 18x8-help did not change.

## Testing
Ran `go test ./internal/ui -update`, then `go test ./internal/ui` (pass) and `go vet ./internal/ui` (clean). The golden diff is 9 files, one line each. `make lint test` was not run in full: the first attempt timed out while downloading modules.

## Open issues
- The full `make lint test` run did not finish here, so other packages are untested. This change touches only `internal/ui` and docs.
- The Dashboard's Issues box title and the PR-hold and queued-slot cards are kept, as the issue proposes; the owner has not confirmed either.

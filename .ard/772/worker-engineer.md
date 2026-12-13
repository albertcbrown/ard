---
role: engineer
status: done
attempt: 1
---
Adds page-specific help and a matching footer for the Timeline view (view 4), listing exactly the keys that work there and marking those that need a selection.

## Changes
- internal/ui/help.go: `timelineHelp()` (Move, Look, Change the issue, Other) returned by `helpFor(4)`. Filter and Run groups are left out because no such key works on view 4.
- internal/ui/timeline.go, view.go: `timelineFooter()` shows `j/k move`, `enter why`, `h human`/`H hold`/`a approve` when wired, `1-5 views` when there is room, and `? all keys`; at most 5 keys and 80 cells.
- internal/ui tests: new help-group, key-consistency (both directions, through the key handler), footer-width and help golden tests; view 4 removed from the shared-help tests (controls_test.go, ui_test.go now use view 5).
- Goldens: timeline footers regenerated; new timeline-help-80x24 and 120x40.
- docs/proposal.md: view 4 help and footer sentences.

## Testing
`go vet ./internal/ui`, `gofmt -l internal/ui` and `go test ./internal/ui` pass. `make fmt` fails on an unrelated fixture (internal/roles/testdata/docs/skips/src/_x.go, deliberately invalid Go), so I ran gofmt and tests on the changed package only. Regenerating goldens changed only timeline goldens.

## Open issues
- Real clash, not rebound: `h H t a o` on view 4 act on the issue selected in views 2/3 (`m.selected`), not the highlighted Not-workable row (`tlSel`). The help says so. A fix would make `selectedIssue()` return the highlighted item's number on view 4; a maintainer should decide.
- Filter and Run groups are empty on this page and omitted.

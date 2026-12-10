---
role: engineer
status: done
attempt: 1
---
Adds keyboard focus to the dashboard (view 1): left/right move focus between the boxes the layout draws, j/k move a per-box selection, enter drills into the focused box's selection and esc restores focus and selection. The old expand field is removed.

## Changes
- `internal/ui/dashfocus.go` (new): box ids, `dashOrder` (boxes drawn at the current size), focus wrap and snap-on-resize, per-box selection, enter targets, `eventIssue` (digits only, from the `issue=N` event attribute), navigation stack.
- `internal/ui/dashboard.go`: `splitHeights` shared by `vsplit` and `dashOrder`; heavy border follows focus; cursor on the selected job and event rows; Selected hint is "enter: open"; expand code removed.
- `internal/ui/keys.go`, `detail.go`, `model.go`: view 1 key hook, `expand` removed, `closeDetail` pops the stack, selections clamped on each snapshot.
- `internal/ui/view.go`: help text and view 1 footer (shows "enter: nothing here" on Budget and Next tick).
- `docs/proposal.md`: Command center view 1 bullet.
- Tests and goldens: focus order, wrap, skipping, enter targets, esc restore, order-matches-frame, focus goldens at 120x40 and 80x24; existing dashboard and help goldens regenerated.

## Testing
`go vet`, `gofmt -l` and `go test ./internal/...` pass. `make lint test` itself timed out in my shell, so I ran its parts separately and did not run the Makefile's linter.

## Open issues
- Nothing-to-open and no-issue messages show as a 4 second toast in the footer, not a sticky status.
- Running and Jobs enter is interim (comment marks part 3).
- The 80x24 help screen lines are shortened because a longer help pushed the quit line off screen.

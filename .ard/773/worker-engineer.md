---
role: engineer
status: done
attempt: 1
---
Adds page-specific help and a footer for the Calm view (view 5), listing exactly the keys its handler works on, grouped in plain words and marking those that need a selection.

## Changes
- `internal/ui/help.go`: `calmHelp()` (Move, Look, Change the issue, Run, Other) wired into `helpFor(5)`. No Filter group, since no filter key works here. The Other group says `n`, `R`, `w`, `[ ]` and left/right do nothing, and the Look group says `enter` expands the card where view 2 opens the issue page.
- `internal/ui/calm.go`, `view.go`: `calmFooter()` (`j/k select  enter details  o open`, then `h human`, `H hold`, `a approve` or `p pause` as controls are wired, at most 5 keys, then `? all keys`). Toasts, statuses and confirm prompts still win.
- `internal/ui/help_test.go`: group test, key-consistency table test against the key handler (both directions, selection cases), footer width and override tests, help golden test. The old "view 5 keeps shared help" test is removed.
- `internal/ui/controls_test.go`, `ui_test.go`: three tests that used view 5 as the "shared help / default footer" view now use view 6.
- Goldens: six calm footers regenerated, `calm-help-80x24` and `calm-help-120x40` added.
- `docs/proposal.md`: key description updated for views 1 to 5 and the view 5 footer.

## Testing
`go vet ./internal/ui` and `go test ./internal/ui` pass; gofmt is clean. `make lint test` timed out in this sandbox (2 minute limit), so only the UI package was run.

## Open issues
- No keys are rebound. `enter` differs from view 2 and the help says so.
- The Filter group is omitted until #744/#780 land a filter key.

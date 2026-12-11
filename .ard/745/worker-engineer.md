---
role: engineer
status: done
attempt: 1
---
Adds an `issues` loop that re-lists open issues from GitHub on a timer (and on `R` in the command center), so the issue list drops issues that were closed or removed on GitHub. This round merges main into the branch and resolves the conflicts.

## Changes
- Issues loop, cache `Replace`/`ReplaceClosed`, `intervals.issues` config, `R` key and toasts, as in earlier rounds.
- docs/proposal.md: kept both sides (the `issues` loop and `R` key text, plus main's view-2 `enter`/`w` keys and "issues paged").

## Conflicts
- docs/proposal.md: merged by hand, keeping this branch's issues-loop text and main's new view-2 key text.
- internal/ui/testdata/*.golden (120x40-help, 200x60-help, stages-120x40/160x45 busy/idle): regenerated with `go test ./internal/ui -update` after the source merge, since they are generated output.

## Testing
Built the repo and ran `go test` for ui, servecmd, config and snapshot; all pass after regenerating the goldens. No conflict markers remain. I did not run the full suite or the linter.

## Open issues
- The reviewer's low note remains: the 120x40 help screen is full, so the added help line pushes content off it.

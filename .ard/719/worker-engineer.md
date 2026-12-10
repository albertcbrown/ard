---
role: engineer
status: done
attempt: 1
---
Adds a "run now" control to the command center: `n` in view 1's Next tick box wakes the selected loop, or after a y/N prompt forces the selected scanner to run once on the next scanners tick. All existing gates (pause, limits, engine readiness, `max_open`) still apply.

## Changes
- `internal/scanner/loop.go`: one-shot forced set (`Force`), consumed by `Tick`, logged as `scanner.forced`.
- `internal/snapshot`: `Scanners` view with last run and next due.
- `internal/servecmd`: `runNowFn` wiring, passed through `runUI`/`runWithUI`.
- `internal/ui`: `WithRunNow`, selectable Next tick box with expanded scanner rows, `n` key, confirm prompt, footer and help text, goldens.
- `docs/proposal.md`: command-center and Observability keys text.

## Conflicts
- `docs/proposal.md`: kept main's Observability bullet (with the `h`/`H` hold text) and re-added the `n` sentence.
- `internal/servecmd/ui.go`, `internal/servecmd/uiserve_test.go`: combined signatures: main's `hold func(n int, label string, release bool)` plus this branch's `runNow` parameter.
- `internal/ui/model.go`: kept both the `runNow` field and main's new `hold` field.
- Help goldens regenerated: the help screen has one more line, so the bottom of the list is cut one row earlier.

## Testing
After resolving, `go build ./...` and `go vet ./...` pass. Tests pass for `internal/ui`, `internal/servecmd`, `internal/scanner` and `internal/snapshot`. The three help goldens failed after the merge and were regenerated with `-update`. I did not run `make lint` or the full `make test`.

## Open issues
None.

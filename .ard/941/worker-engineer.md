---
role: engineer
status: done
attempt: 1
---
Adds `n` (action `run_now`) to the command center's scanner page. It asks `Run scanner <name> now? [y/N]` and forces the scanner through the existing run-now path. While a run is in progress it queues another and toasts that it runs again when it ends.

## Changes
- internal/keymap/keymap.go: new remappable `run_now` action on the scanner screen.
- internal/ui/scannerpage.go, keys.go, model.go, runnow.go: `n` handling (not in the log view, not without a run-now function), `scannerBusy()`, `runNowScannerCmd` and the already-running toast; row 1 hint shows the effective key.
- internal/ui/view.go: the scanner page now has a bottom row that shows the prompt, quit confirm, status or toast, in both runs and log views.
- internal/ui/help.go: scanner help gets a Run section (queueing, built-ins, gates, pause); the "changes nothing" and "n does not run" lines are gone.
- docs/proposal.md: the scanner page bullet describes the new `n` and help groups.
- Tests and goldens: new run-now tests (prompt, cancel, log view, nil run-now, success, failure, running toasts) and goldens at 80 and 120 columns; the scanner-help, scanner-page 120 and remap tests are updated.

## Testing
`go test ./internal/ui ./internal/keymap ./internal/servecmd` passes, and gofmt is clean on the changed files. I did not run the full `make lint test`; a full `go test ./...` timed out in this environment.

## Open issues
- The already-running toast is decided in the UI from the page's run list, as the plan says.
- A forced run dropped for no free slot, the usage limit or a skip is still lost silently; help documents it.
- Open issue #907 touches the same files, so a rebase may be needed.

---
role: engineer
status: done
attempt: 1
---
Decides the UI mode, opens serve.log and builds the tee'd logger before dependencies are built, so the GitHub client, effect layer, redactor and startup lines log to serve.log and the events ring instead of over the terminal UI. While the UI runs, the default slog logger and os.Stderr are redirected to serve.log and restored on exit.

## Changes
- internal/servecmd/serve.go: ring and tee logger created before `build`; `build` receives a copy of the Env whose Log and Stderr are the tee'd logger and the log file (so `buildDeps`, `GhFallback` and the redactor use them without a signature change); with the UI on, `slog.SetDefault` plus stderr redirect with deferred restore (before the `logs:` line prints); test seams `uiWantedFn` and `runUI`.
- internal/servecmd/uilog.go: `redirectStderr`, a pipe copied into the rotating log file. fd 2 is untouched, so runtime panic traces still reach the terminal.
- internal/servecmd/uiserve_test.go: UI-forced test (stdout/stderr empty apart from `logs:`, serve.log has `msg=effect` including from a nil-logger component, Snapshot.Events has the effect, state restored), startup error test, `--no-ui` effect-on-stderr test, `redirectStderr` test.

## Testing
`go test ./internal/servecmd/` passes; gofmt and go vet clean. Did not run the full `make lint test`.

## Open issues
- Deviation from the plan: the `builder` signature is unchanged; the Env copy carries the logger and stderr instead, avoiding edits to every fake builder.

---
role: engineer
status: done
attempt: 1
---
Adds `costs` and `disk` to the nameable loop lists and makes `--loops` always keep them, so a loop filter no longer drops the cost tables and low-disk notices.

## Changes
- internal/servecmd/serve.go: `costs` and `disk` in `knownLoops`; new `alwaysOn` set that `selectLoops` keeps regardless of `--loops`.
- internal/cli/cmd_serve.go: `ServeLoopNames` updated; `--loops` help says they always run.
- internal/servecmd/loops_test.go: updated lists and new selectLoops cases.
- docs/site/operations.md: all loops listed with one line each; always-on note.
- docs/proposal.md: full loop list and always-on note.

## Testing
`go test ./internal/servecmd ./internal/cli` passes. `make lint` was not run.

## Open issues
- Operations.md descriptions of janitor, merger, triage/workers/reviewers, scanners are brief and written from names, not verified against code.
- Issue #1260 edits the same docs section; expect a conflict.

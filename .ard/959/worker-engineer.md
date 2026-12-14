---
role: engineer
status: done
attempt: 1
---
Updates `ard serve` help: `--ui` no longer says read-only and names the actions the UI takes, and `--loops` lists every loop, built from a new exported `cli.ServeLoopNames`.

## Changes
- `internal/cli/cmd_serve.go`: new `ServeLoopNames`; `--loops` and `--ui` help reworded.
- `internal/cli/cli_test.go`: `TestServeHelpListsLoops` checks `serve --help` names every loop and has no "read-only".
- `internal/servecmd/loops_test.go`: `TestServeLoopNamesMatchKnownLoops` keeps the list equal to `knownLoops`.

## Testing
`go test ./internal/cli ./internal/servecmd ./cmd/ard` passes. No help goldens or other mentions of the old text exist.

## Open issues
- `internal/cli` cannot import `internal/servecmd`, so the list is duplicated and guarded by a test instead of generated.
- The audit's `notify` loop is named `limits` in the code; the code's name is used.

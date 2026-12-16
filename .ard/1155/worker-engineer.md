---
role: engineer
status: done
attempt: 1
---
Adds tests that call `NewRoot` directly, which closes the missing-tests finding. No production code changes.

## Changes
- internal/cli/root_test.go (new): checks root metadata, persistent flags and defaults, the registered subcommand set (no `completion`), the version template, binding of flags to `app.Globals`, and setup errors for a bad `--repo` and a bad log level.

## Testing
Ran `go test ./internal/cli/ -run NewRoot`, which passes. gofmt reports nothing. I did not run `make lint test`.

## Open issues
None.

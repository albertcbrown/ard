---
role: engineer
status: done
attempt: 1
---
Adds a table-driven `TestCommand` that calls `labelsync.Command` by name, so the `ard labels sync` handler is exercised by the tests. No production code changed.

## Changes
- `internal/labels/labelsync/cmd_test.go`: `TestCommand` with six cases (missing config path, invalid config, bad `--repo`, no repo and no origin remote, no credentials, conflicting token and App auth). Every case clears the GitHub auth env vars with `t.Setenv` and fails before a client is built, so there is no network access.

## Testing
`go test ./internal/labels/labelsync/ -cover` passes (91.0% of statements). `gofmt` and `go vet` are clean. I did not run `make lint test`.

## Open issues
- The `effects.Open` success branch in `Command` stays uncovered. Covering it would need an injectable opener, which the plan does not include.

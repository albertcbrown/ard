---
role: engineer
status: done
attempt: 1
---
Adds tests that call `Ignored` and `WouldCycle` by name, so the missing-tests findings for internal/deps are resolved. No production code changed.

## Changes
- internal/deps/deps_test.go: `TestIgnored` (table of ignored and non-ignored paths) and `TestWouldCycle` (direct, transitive, none, self, pending edges, diamond, existing cycle, error, maxWalk cutoff).

## Testing
`go test ./internal/deps/` passes, and so do `go vet` and the targeted `-run 'TestIgnored|TestWouldCycle' -v` run. The full `make lint test` timed out in this environment while downloading modules, so I did not run it to completion.

## Open issues
- `make lint test` was not completed here (module download timeout); CI should confirm.

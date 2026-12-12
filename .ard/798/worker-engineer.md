---
role: engineer
status: done
attempt: 1
---
Adds tests that call `RebuildState`, `Serve` and `buildReader` by name, so the missing-tests findings for `internal/servecmd` are covered. No production code changed.

## Changes
- `internal/servecmd/rebuild_test.go`: `TestBuildReaderNoCredentials`, `TestBuildReaderWithToken`, `TestRebuildStateHandlerUnknownScanner`, plus a helper that sets a temp `HOME` and blanks the GitHub credential variables.
- `internal/servecmd/serve_test.go`: `TestServeHandlerBadLoops` (unknown loop gives `ExitError` code 2).

## Testing
Ran `go test ./internal/servecmd -run 'BuildReader|RebuildStateHandler|ServeHandler'`: pass. `gofmt -l` and `go vet` on the package are clean. I did not run the full `make lint test`.

## Open issues
- The optional `Serve` credentials test (plan step 5) was skipped; the bad-loops test already covers `Serve` by name.

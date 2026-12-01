---
role: engineer
status: done
attempt: 1
---
Adds doc comments to the two undocumented exported ExitError methods, as the docs scanner reported. No behaviour change.

## Changes
- internal/cli/app.go: doc comments on ExitError.Error and ExitError.Unwrap; gofmt separated the two one-line methods with a blank line.

## Testing
Ran `go test ./internal/cli` (pass) and `gofmt` on the file (clean). Did not run the full `make lint test`. No new tests; comments only.

## Open issues
None.

---
role: engineer
status: done
attempt: 1
---
Adds `TestShortSec` so `Zone.ShortSec` is called by name in the timefmt tests, as the scanner finding asks.

## Changes
- `internal/timefmt/timefmt_test.go`: new table test with subtests for Los Angeles (23:30:45), Berlin (08:30:45), the zero zone (07:30:45) and zero seconds (07:30:00). The zero-zone cases are separate subtests, so they still run when tzdata is missing. No production code changed.

## Testing
Ran `go test ./internal/timefmt/` (pass) and `gofmt -l` (clean). Did not run `make lint test`.

## Open issues
None.

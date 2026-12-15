---
role: engineer
status: done
attempt: 1
---
Rewrites the untagged switch in `Error.Error` as a tagged switch on `e.Key`, which is what staticcheck QF1002 asks for. Output is unchanged.

## Changes
- internal/config/errors.go: `switch e.Key { case "": ... default: ... }`.

## Testing
Ran `go test ./internal/config/`; it passes. Existing tests in load_test.go already cover both the keyed and unkeyed forms, so I added none. I did not run `make lint`.

## Open issues
None.

---
role: engineer
status: done
attempt: 1
---
Checks the error from `fmt.Sscanf` in `blockerRow` so errcheck no longer reports it, keeping the old behaviour: a blocker name that does not parse leaves the number at zero.

## Changes
- `internal/ui/related.go`: `blockerRow` now checks the `Sscanf` error and resets Number to 0 on failure, with a comment. `#12abc` still parses as 12.
- `internal/ui/related_test.go`: `TestBlockerRow` has new cases for `#abc`, `acme/lib#` and `#12abc`.

## Testing
Ran `go test ./internal/ui/`; it passes. The implementation was already on the branch from an earlier run, so this run made no new edits. I did not rerun golangci-lint here.

## Open issues
None.

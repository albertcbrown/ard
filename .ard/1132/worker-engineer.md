---
role: engineer
status: done
attempt: 1
---
Converts two untagged switches to tagged switches to clear the staticcheck QF1002 findings, with no behaviour change.

## Changes
- internal/ui/keys.go: the "open" key switch now uses `switch m.view { case 5: ... }`.
- internal/ui/view.go: the header box loop now uses `switch i { case 0: ... case 1: ... }`.

## Testing
gofmt reports nothing for internal/ui; `go test ./internal/ui/` passes. The full `make lint test` was not run, so the linter has not confirmed the findings are gone. No new tests, since existing ones cover both paths.

## Open issues
None.

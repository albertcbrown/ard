---
role: engineer
status: done
attempt: 1
---
Adds unit tests for the three uncovered servecmd control helpers (max-pods lookup, slot up, slot down). Test-only; no production code changes.

## Changes
- internal/servecmd/controls_test.go: `TestCfgMax` (default without config, configured value) and `TestSlotUpDown` (pool-not-ready path, step up/down with pool max checked, lower and upper at-limit messages).

## Testing
Ran `go test ./internal/servecmd` (passes), `go vet ./internal/servecmd` and gofmt (clean). Did not complete `make lint test` for the whole repo: the first attempt timed out while downloading modules.

## Open issues
- The optional draining case for SlotDown (held slots above the new max) was skipped as heavy setup.

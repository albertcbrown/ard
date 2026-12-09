---
role: engineer
status: done
attempt: 1
---
Adds doc comments to the exported janitor names the docs scanner reported as undocumented. Comment-only; no behaviour change.

## Changes
- internal/janitor/janitor.go: block comment on the `Name`/`Retention`/`Interval`/`Period` const block; doc comments on `Janitor.Name` and `Janitor.Interval` (each now on its own line, gofmt-clean).

## Testing
Ran `gofmt -l internal/janitor` (clean) and `go test ./internal/janitor/...` (pass). No new tests, since only comments changed. Did not run `make lint` or the docs scanner.

## Open issues
None.

---
role: engineer
status: done
attempt: 1
---
Adds doc comments to the two exported const blocks in the config package that the docs scanner reported as undocumented. Comment-only; no behaviour change.

## Changes
- internal/config/types.go: doc comment on the Kind const block (starts with KindScanner) and on the Route const block (starts with RoutePending).

## Testing
Ran gofmt -l on internal/config (clean) and go test ./internal/config (pass). I did not run make lint test or the docs scanner.

## Open issues
None.

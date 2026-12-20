---
role: engineer
status: done
attempt: 1
---
Removes two unused unexported declarations in internal/ui that the lint `unused` scanner reported.

## Changes
- internal/ui/issuelist.go: deleted the unused `ilSortNames` var.
- internal/ui/logview.go: deleted the unused `(*logViewport).resetX` method.

## Testing
Ran `go build ./...`, `gofmt -l internal/ui` (clean) and `go test ./internal/ui`; all pass. I did not run golangci-lint or the full `make lint test`. No new tests: this is pure dead-code removal.

## Open issues
None.

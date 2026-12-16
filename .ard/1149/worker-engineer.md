---
role: engineer
status: done
attempt: 1
---
Removes the unused `hasStage` helper, which the lint scanner flagged as dead code. No behaviour changes.

## Changes
- internal/controller/approvals.go: deleted `hasStage`. The `labels` import is still used elsewhere in the file.

## Testing
Ran `go build ./...`, `go vet ./internal/controller` and `go test ./internal/controller`; all pass. I did not run `make lint` or `make fmt`. No new tests, since this is a dead-code removal.

## Open issues
None.

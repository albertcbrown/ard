---
role: engineer
status: done
attempt: 1
---
Upgrades the direct dependency charm.land/bubbletea/v2 from v2.4.1 to v2.4.2, a patch release, so the lts scanner finding is cleared.

## Changes
- go.mod, go.sum: bubbletea bumped to v2.4.2 via `go get` and `go mod tidy`; no other module version changed.

## Testing
Ran `make lint test` (go vet and go test ./...); all pass, including internal/ui. No code changes were needed.

## Open issues
None.

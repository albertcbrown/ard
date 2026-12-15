---
role: engineer
status: done
attempt: 1
---
Bumps the direct dependency charm.land/lipgloss/v2 from v2.1.0 to v2.1.1 (patch release), as the scanner issue requests.

## Changes
- go.mod, go.sum: lipgloss v2.1.1 via `go get` and `go mod tidy`; no other module changed.

## Testing
Ran `make build` (succeeds, CGO_ENABLED=0) and `make lint test`; all packages pass, including internal/ui. No code or golden changes were needed.

## Open issues
None.

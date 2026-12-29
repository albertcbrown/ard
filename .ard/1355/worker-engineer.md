---
role: engineer
status: done
attempt: 1
---
Bumps the direct dependency lipgloss v2 from v2.1.1 to v2.1.2 (patch release) in go.mod and go.sum.

## Changes
- go.mod, go.sum: lipgloss v2.1.2; `go mod tidy` also moved the indirect ultraviolet requirement to a newer pseudo-version.

## Testing
Ran `go get charm.land/lipgloss/v2@v2.1.2`, `go mod tidy`, then `make lint test`; no failures.

## Open issues
None.

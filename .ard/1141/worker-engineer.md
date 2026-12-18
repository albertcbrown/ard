---
role: engineer
status: done
attempt: 1
---
Replaces the struct-literal copies of `Sidecar` with type conversions in the config renderer, fixing staticcheck S1016. No behaviour change.

## Changes
- internal/config/render.go: `sidecarYAML(sc)` for sidecars and `sidecarYAML(*r.RolesRepo)` for roles_repo; comment on `sidecarYAML` noting its fields must match `Sidecar`.

## Testing
Ran `go test ./internal/config/`: passes. gofmt clean. Did not run the full `make lint test`. No new tests (pure refactor).

## Open issues
None.

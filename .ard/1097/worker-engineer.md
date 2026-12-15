---
role: engineer
status: done
attempt: 1
---
Bumps the direct dependency charm.land/bubbletea/v2 from v2.1.1 to v2.3.0. No code changes were needed.

## Changes
- go.mod, go.sum: bubbletea v2.3.0, plus the requirement-driven moves: x/ansi v0.11.9 to v0.12.0, ultraviolet to the 20261204 pseudo-version, and new indirect bits-and-blooms/bitset v1.24.6.

## Testing
Ran `go get` and `go mod tidy`, then `make build` and `make lint test`. The build and all test packages pass, including internal/ui. `go vet` prints a parse error for internal/roles/testdata/docs/skips/src/_x.go, a deliberately malformed fixture that this change does not touch.

## Open issues
None.

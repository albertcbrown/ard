---
role: engineer
status: done
attempt: 1
---
Bumps golang.org/x/tools from v0.52.0 to v0.54.0, the version the scanner reported. The module is used only by the architecture test.

## Changes
- go.mod, go.sum: x/tools v0.54.0; `go get` and `go mod tidy` also moved indirect x/mod (v0.44.0), x/sync (v0.25.0) and x/sys (v0.51.0). The `go 1.27` directive is unchanged.

## Testing
Ran `make lint test`: all pass, including the architecture test, which needed no source change. `go mod verify` reports all modules verified.

## Open issues
None.

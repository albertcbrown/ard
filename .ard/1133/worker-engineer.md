---
role: engineer
status: done
attempt: 1
---
Moves the pinned check of the startup polling loop in TestServeSecondInstanceExits into the loop condition, which clears the staticcheck QF1006 finding. Behaviour is unchanged.

## Changes
- internal/servecmd/serve_test.go: `for { if f.Pinned(1) { break } ... }` becomes `for !f.Pinned(1) { ... }`. The deadline check and sleep stay as they were.

## Testing
- `go test ./internal/servecmd/ -count=1` passes.
- gofmt reports nothing, and golangci-lint on the package no longer reports QF1006.
- I did not run the full `make lint test`.

## Open issues
- Issue #1138 (QF1008) may edit the same file, so the two changes could conflict at merge.

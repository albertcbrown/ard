---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change bumps golang.org/x/sys from v0.50.0 to v0.51.0 in go.mod and go.sum only, as the issue asks. The build succeeds and `go mod verify` passes. Approved.

## Checks
- Build: `go build ./...` completed without errors.
- `go mod verify`: all modules verified, so the new go.sum hashes match the module cache.
- Lint: skipped; the change touches only module files and adds no code.
- Diff coverage: skipped; the change adds no code lines.

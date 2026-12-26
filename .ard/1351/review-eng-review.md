---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change bumps doublestar/v4 from v4.10.7 to v4.10.9 in go.mod and go.sum only, as plan.md describes. The config tests pass. Approved.

## Checks
- Lint: skipped. The change adds no code lines, only module files.
- `go mod verify`: all modules verified, so the go.sum hashes match the downloaded module.
- `go test ./internal/config/...`: passes. This is the package that uses the glob matcher.
- Diff coverage: skipped; the change adds no code lines.
- Fetched files: the change adds no fetched files. It only updates a Go module pin.

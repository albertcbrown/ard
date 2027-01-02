---
role: engineer
status: done
attempt: 1
---
Raises the `go` directive in go.mod to 1.27.5, the release that fixes the net/http/httputil ReverseProxy trailer CPU advisory, so an older 1.27.x toolchain can no longer build the module. The CI and release workflows read the version from go.mod, so they follow automatically.

## Changes
- go.mod: `go 1.27` plus `toolchain go1.27.5` becomes a single `go 1.27.5` line. This change is already on the branch.

## Testing
- The previous `make lint test` run failed in `internal/docscheck` (`TestRealDocsCommandsExist`). It reported that docs/site/cli.md mentions `ard --help` and `ard help`, and the test's command tree has neither. The failure does not come from this change: go.mod is the only file touched, and the other packages pass. I did not run the test on the parent commit.
- I did not change the docs or the test. The failure is the same as before.
- `go build ./...` passes and `go mod tidy` leaves no diff.
- `govulncheck ./...` reports no vulnerabilities.

## Open issues
- `TestRealDocsCommandsExist` still fails and needs a separate fix: either docs/site/cli.md or the docscheck command tree, which lacks cobra's built-in help command and flag.

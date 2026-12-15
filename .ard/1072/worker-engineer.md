---
role: engineer
status: done
attempt: 1
---
Replaces SHA-1 with SHA-256 truncated to 20 bytes for the dry-run synthetic commit identifier, so the two gosec `//nolint` directives in the effects package are no longer needed.

## Changes
- internal/effects/dryrun.go: import `crypto/sha256`; `Commit` hashes with `sha256.New()` and hex-encodes the first 20 bytes, keeping the 40-hex git-SHA shape. Both `//nolint` directives removed; comment updated.

## Testing
The previous `make lint test` run failed in many unrelated packages (closeout, committer, executor/local, gitx, initcmd, merger, servecmd, setupcmd, ui, worker and others). Those failures are git/sandbox/browser-opener environment errors, not caused by this change. `internal/effects` passed in that run. I reran `go test ./internal/effects/` (ok), `go vet` and `gofmt -l` on the package (clean). No code changed this round. No `nolint` remains in dryrun.go.

## Open issues
- The unrelated package failures remain and are outside this change.

---
role: engineer
status: done
attempt: 1
---
Moves two test helpers that the default build flagged as unused into the build-tagged test files that call them, so the lint scanner no longer reports them.

## Changes
- cli_integration_test.go (tag integration): now holds `countEvents`, moved from real_test.go.
- real_test.go: `countEvents` and the unused `bytes` import removed.
- capture_test.go (tag integration && capture): now holds `currentScrubEnv`, moved from scrub_test.go, with `os/user` imported.
- scrub_test.go: `currentScrubEnv` and the `os` and `os/user` imports removed.

## Testing
- `go vet` passes on the default build, with `-tags integration` and with `-tags 'integration capture'`.
- `go test ./internal/agent/claude/` passes.
- `golangci-lint run ./internal/agent/claude/...` reports no `unused` findings.
- I did not run the integration or capture tests, because capture makes paid calls.
- I ran `make lint test` once, but it timed out here, so I ran the pieces separately.

## Open issues
- golangci-lint still reports one staticcheck S1002 finding at parse.go:207. It was there before this change and is outside its scope, so I left it.

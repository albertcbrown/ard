---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change moves `countEvents` and `currentScrubEnv` into the build-tagged test files that are their only callers. That clears the `unused` findings in the default build. It adds no behaviour, and it matches the issue.

## Checks
- Lint: `make lint` runs `go vet ./...` and `gofmt -l`. I ran `go vet` on the changed package under the default tags, `integration`, and `integration capture`. All three were clean, and gofmt reported nothing.
- Tests: `go test ./internal/agent/claude/` passed.
- Diff coverage: skipped. The change only moves helper functions, and the call sites are in tagged files.
- I did not run golangci-lint's `unused` linter itself. Whether it still reports under the default build is inferred from the move, not observed.

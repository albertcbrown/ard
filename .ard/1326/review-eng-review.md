---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds one test, `TestPeekBlockedBy`, which calls `PeekBlockedBy` by name, as the issue asks. The test covers open and closed blockers, no call counting, an unknown issue, a foreign-repo ref and a returned slice that doesn't alias state. Approved.

## Checks
- Lint: the repository's lint entry point was not run. `go vet` and `gofmt -l` on `internal/github/fake` report nothing.
- Tests: `go test ./internal/github/fake -run TestPeekBlockedBy` passes.
- Diff coverage: the change adds only test code, so there are no production lines to cover. The test executes all of `PeekBlockedBy`.

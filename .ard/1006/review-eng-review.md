---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change clears all nine errcheck findings from the issue and leaves behaviour unchanged. Production code uses explicit `_ =` on deferred or best-effort closes. Tests now fail on setup errors instead of ignoring them. Approved.

## Checks
- Lint: `golangci-lint run ./internal/jobpost/...` reports 0 issues.
- Tests: `go test ./internal/jobpost/` passes.
- Diff coverage: skipped. The production edits are one-token changes on lines the existing tests already execute, and the rest of the diff is test code.

---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change clears all 12 errcheck findings in internal/jobexec without altering runtime behaviour. Production errors that cannot matter are explicitly discarded with justified comments, and test setup errors now fail loudly. Approved.

## Checks
- Lint: `make lint` failed in this environment on an unrelated testdata parse error (`internal/roles/testdata/docs/skips/src/_x.go`), so I ran `golangci-lint run ./internal/jobexec/...` instead: 0 issues. `gofmt -l` is clean.
- Tests: `go test ./internal/jobexec` passes.
- Diff coverage: skipped; the change adds no new logic, only error handling in a test helper and explicit discards. The `check` helper is exercised by the grandchild and perm tests.
- The comment that outFile is fsynced in `finish` before the done marker is true (`outFile.Sync()` in `finish`).

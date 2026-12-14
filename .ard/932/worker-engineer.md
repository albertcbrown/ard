---
role: engineer
status: done
attempt: 1
---
Fixes the unchecked-error lint findings in internal/executor/workspace: best-effort cleanup calls get explicit, commented discards, real cleanup failures are joined into returned errors, and test setup calls fail the test.

## Changes
- fs.go: explicit `_ = os.Chmod` in ChmodWritable (best effort).
- populate.go: deferred `r.Close()` wrapped with an explicit discard.
- prepare.go: failure defer joins RemoveAllWritable errors; WorktreePrune discarded explicitly; log file Close is checked (path registered for cleanup first); Discard joins os.Remove errors except not-exist.
- remove.go: the WorktreeRemove failure branch appends the RemoveAllWritable error; the empty-dir os.Remove is an explicit discard.
- Tests: populate_test, prepare_test and sidecar_test check setup errors with t.Fatal; new TestDiscardMissingLogs.

## Testing
The previous `make lint test` run failed only in internal/executor/local: TestContainerCPUThroughDocker, "docker stats: signal: killed" after 5s. It needs a running Docker daemon and does not touch the workspace package. Rerun alone, it passes. No code change was needed for this round. `go test ./internal/executor/workspace/` passes; every other package in the log passed.

## Open issues
- TestContainerCPUThroughDocker is flaky or environment-dependent (Docker stats timeout); unrelated to this change.
- golangci-lint reported one unrelated `unused` finding (embedded `nopGit` in prepare_test.go:17), left as is.

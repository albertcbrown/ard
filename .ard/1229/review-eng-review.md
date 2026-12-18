---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/reaper/retention.go"
    line: 63
    severity: medium
    blocking: false
    message: |
      A job with no usable handle now gets `Handle{JobID: id}` and is passed to every executor, including kube.
      kube `Cleanup` builds paths from `h.Worktree` (`".input"`, `".result"`, `".done"` relative to the process cwd) and, with an empty Kind, skips pod and Secret deletion.
      This is harmless in practice but untested (the worker's report says so). Guard against an empty Worktree in kube `Cleanup`, or skip the minimal-handle path for executors that are not Sweepers, and add a test.
  - file: "internal/reaper/sweep.go"
    line: 31
    severity: low
    message: |
      `sweepOrphans` removes an entry when `Store.Job` returns ErrNotFound. A very new job whose row is not yet written is protected only by the one-hour mtime grace.
      That is acceptable, but the mtime of the directory itself may not change while a long prepare runs. Consider also comparing against the newest child mtime. Not blocking.
---
The change matches the plan. `cleaned_at` is now set only after removal succeeded, step entries are removed by name, and a dry-run-aware orphan sweep was added. Tests cover the cases the issue names, and the docs were updated. I found no blocking problems.

## Checks
- `make lint`: it printed only a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, which this change did not touch. I did not get a clean pass or fail from it. golangci-lint was not confirmed.
- `go test ./internal/reaper ./internal/executor/...`: all packages pass.
- Diff coverage: I did not run a coverage profile. By reading, the new functions are exercised by `TestSweepOrphans`, `TestSweepSkipsHeldSlot`, `TestRemoveJobEntries`, `TestEntryJobID`, `TestRemoveWorkEntryRejectsOutside`, `TestRetentionCleanupFailureRetries` and `TestCleanupRemovesStepEntriesWithoutHandlePaths`.
- The `Local.WorkEntries` and `Local.RemoveWorkEntry` wrappers are only reached through the workspace tests.

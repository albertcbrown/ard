---
role: engineer
status: done
attempt: 1
---
Retention now marks a job cleaned only after its directories are really removed, removes the job's step worktrees and homes with it, and a new reaper sweep removes orphaned work-directory entries. Before, a job with no usable stored handle was marked cleaned without anything being removed, and step homes (`<id>t<n>.home`) had no owner.

## Changes
- `internal/executor/workspace/entries.go` (new): exported name helpers (`IsULID`, `JobSuffix`, `OwnEntry`, `EntryJobID`) moved from the local executor, plus `WorkEntries`, `RemoveWorkEntry` (path-checked, makes trees writable) and `RemoveJobEntries` (removes `<id>`, `<id>.home`, `<id>t<n>`, `<id>f<n>` and their homes by name, no handle needed). `remove.go` skips `git worktree prune` for a handle with no RepoDir.
- `internal/executor`: new `WorkEntry` type and `CleanupOptions.WithSteps`. Only retention sets it, because a worker's own mid-run cleanups must not remove steps still in use (an early version without the option broke the worker end-to-end test).
- `internal/executor/local`: `Cleanup` honours `WithSteps`; `WorkEntries`/`RemoveWorkEntry` expose the work directory; `outside.go` delegates to the workspace helpers.
- `internal/reaper/retention.go`: a missing or undecodable handle now gets a minimal handle (job id) and is cleaned by name; a cleanup failure logs `executor.cleanup_failed`, returns the error and leaves `cleaned_at` NULL so the next tick retries.
- `internal/reaper/sweep.go` (new), `reaper.go`: optional `Sweeper` interface (kube does not implement it); `sweepOrphans` runs on the first tick and every 10 ticks. It removes entries whose job has no row, or is ended, past `keep_until` and cleaned. It skips running jobs, jobs holding a pool slot, uncleaned or kept jobs, entries under an hour old and non-job names. Dry-run only logs `reaper.sweep_would_remove`; removals log `reaper.sweep_removed`.
- `docs/proposal.md`: Retention paragraph describes step artefacts, the `cleaned_at` rule, retry and the sweep.

## Testing
`go vet ./...` and `go test` for `internal/reaper`, `internal/executor/...`, `internal/worker`, `internal/servecmd`, `internal/state/...` pass. I did not get a full `make lint test` through (it timed out here), and golangci-lint was not run. Added: sweep table tests (orphan, dry-run, grace, running, uncleaned, past retention, future keep_until, slot held, read-only module cache, non-job names kept), retention tests (no-handle cleanup by id, failure leaves `cleaned_at` NULL then retries), workspace tests (step entries and read-only trees removed, prefix ids and symlink targets kept, path outside the work directory refused), and a local `Cleanup` test with an empty-path handle.

## Open issues
- The false `cleaned_at` cause is inferred from the code (no decodable handle was still marked cleaned); I did not reproduce the 4 host examples.
- `ard:keep` is honoured in the sweep only through `keep_until`, since the sweep makes no GitHub calls.
- The last done-when item (no stale entries on the owner's host after the first sweep) must be confirmed by a maintainer after deploy.
- Cleanup with a minimal handle on the kube executor is untested.

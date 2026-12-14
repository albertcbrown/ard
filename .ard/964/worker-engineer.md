---
role: engineer
status: done
attempt: 1
---
Host jobs now fail with `wrote outside its worktree: <path>` when the agent writes into the shared work directory outside its worktree, instead of `role file missing`. The stray entries are removed and logged as `executor.outside_write`. The prompt also tells the agent to keep outputs under the current directory.

## Changes
- `internal/executor/local/outside.go` (new): job-entry matching (`<ulid>`, `.home`, `t<n>`, `f<n>`, `lanes`), a snapshot of non-job entries at Start, and post-exit detection and removal. Entries are removed with RemoveAll on the Lstat'ed path, so symlinks are never followed. Pre-existing entries and the job's own entries are ignored. Docker jobs are not checked.
- `internal/executor/local/proc_unix.go`, `internal/executor/executor.go`: `Status.OutsideWrites`, filled after the process exits.
- `internal/closeout/closeout.go`, `internal/reaper/finish.go`: cause `outside_write` (not retried, first 5 paths plus "(+N more)").
- `internal/agent/claude/prompt.go`, `internal/agent/kimi/prompt.go`: a fixed "repository is the current directory, never cd elsewhere" line for non-scanner stages.
- `docs/proposal.md`: records the HOME setting and the check.
- Tests: new `outside_test.go`; `TestCauseOfOutsideWrite`; the claude triage golden was updated. The fake agent now writes `<job>.grandchild` instead of `grandchild.<job>`, because the old name would count as a stray.

## Testing
`go test ./internal/executor/... ./internal/reaper/... ./internal/agent/... ./internal/closeout/...` passes, and `go vet ./internal/...` is clean. New tests cover the job-entry table, `HOME` and `~` equal to the job home, stray removal with the log event, siblings, pre-existing entries and symlinks surviving, a clean job, and a docker handle. I did not run the full `make lint test`.

## Open issues
- The check of the controller's clone is not done (the plan left it out).
- Naming a path from the agent's final message (issue item 3) is left as a follow-up.
- `HOME` was already the job home; the incident likely used an absolute path.
- A stray from a concurrent job may be attributed to whichever job exits first.
- The job's own-entry match is by job ID prefix, so a stray named like `<jobid>...` is ignored.
- The kimi prompt has no test for the new line; the code path is shared with claude.
- `docs/proposal.md` may conflict with other open issues.

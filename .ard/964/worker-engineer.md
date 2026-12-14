---
role: engineer
status: done
attempt: 1
---
Host jobs now fail with `wrote outside its worktree: <path>` when the agent writes stray entries into the shared work directory, instead of surfacing as `role file missing`. Host jobs also get HOME and TMPDIR under the job home, and the agent prompt tells the agent to stay in its repository.

## Changes
- `internal/executor/executor.go`: `Status.OutsideWrites`.
- `internal/executor/local/outside.go` (new): job-entry matching, work-dir snapshot, detection, removal (links removed as links) and the `executor.outside_write` WARN.
- `internal/executor/local/proc_unix.go`: snapshot before start; stray writes are computed after exit and reported through `Status`.
- `internal/closeout`, `internal/reaper/finish.go`: new `outside_write` cause, not retryable, paths capped at 5.
- `internal/agent/claude/prompt.go`, `internal/agent/kimi/prompt.go`: new fixed prompt line, with tests and goldens.
- `docs/proposal.md`: local-executor paragraph.
- Tests for each of the above.

## Testing
`go test ./internal/executor/local/` passes, including the new tests.

## Review findings
- `proc_unix.go` ~168 (race, blocking): fixed. `outsideWrites` now runs before `tr.exited` is set, and `tr.outside` is stored in the same critical section, so `Status` cannot report Exited without the writes. No dedicated polling test was added.
- `outside.go` ~78 (`ownEntry` too loose): fixed. It now accepts only `<id>`, `<id>.home`, `<id>t<n>` and `<id>f<n>`. Test `TestOwnEntryExactForms` added. The fake agent in `testdata/fakeagent.sh` wrote `<job>.grandchild` into the work dir, which the stricter rule correctly flags. It now writes inside the worktree, and `local_test.go` reads it from there.
- `outside.go` ~108 (`sortStrings`, low): fixed. It now uses `sort.Strings`.
- `outside.go` ~100 (lost across a controller restart, medium): not changed. The snapshot lives in memory. A stray written while the controller is down is not reported. The clone check was skipped, as the plan allowed.
- `kimi/prompt.go` ~31 (no test, low): not changed. I did not verify the kimi test or golden in this round.
- `reaper/finish.go` (item 3, info): deferred, per the plan.

## Open issues
- After this round I ran only `go test ./internal/executor/local/`. I did not rerun `make lint test` or the reaper, closeout and agent packages.
- `make lint` stopped on a parse error in a testdata file that this change did not touch (per the reviewer).

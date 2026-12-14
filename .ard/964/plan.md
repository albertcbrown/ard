# Plan for #964

## Implementation

### Steps

Findings first. `hostEnv` in `internal/executor/local/env.go` already sets `HOME=h.Home` (the `<ulid>.home` dir) and `TMPDIR=h.Home/tmp` for host jobs, and no test pins it. The preamble in `userMessage` (`internal/agent/claude/prompt.go`) and its kimi twin (`internal/agent/kimi/prompt.go`) only says "relative to the working directory"; it does not forbid `cd`. Nothing checks for writes outside the worktree. `Status` has no way to carry such a finding, and `reaper.CauseOf` (`internal/reaper/finish.go`) has no cause for it, so a stray write surfaces as `role file missing` (`readResult`, `internal/closeout/prepare.go`).

1. `internal/executor/executor.go`: add `OutsideWrites []string` to `Status` (absolute paths of stray entries; empty normally). Existing consumers are unaffected.
2. New `internal/executor/local/outside.go`:
   - `func isJobEntry(name string) bool`: true for `<ulid>` (26-char Crockford base32), `<ulid>.home`, `<ulid>t<n>`, `<ulid>f<n>` if the worker's fix steps use such dirs (check `internal/worker/run.go` ~line 851 and `internal/executor/workspace/layout.go`), and `lanes`.
   - `func (l *Local) snapshotWorkDir(h executor.Handle) map[string]struct{}`: names under `filepath.Dir(h.Worktree)` that are NOT job entries, taken at `Start` for host jobs (`h.Kind == "host"`).
   - `func (l *Local) outsideWrites(h executor.Handle, before map[string]struct{}) []string`: after exit, list the same dir; an entry counts only if it is not a job entry, was not in `before`, and its mtime is not before `h.StartedAt`. That keeps one job from flagging or removing entries that predate it, and job directories of concurrent jobs never match. (A stray left by a concurrent job could still be attributed to this one; it is a real stray either way, so accept it and state so in a code comment.) Remove each stray with `os.RemoveAll` on the `Lstat`ed path (never follow symlinks; refuse anything whose `filepath.Dir` is not the work dir), and `slog` WARN `executor.outside_write` with `job`, `paths`, `removed`. Deleting (not keeping) is the chosen handling: the job home is removed at Cleanup anyway, and the paths stay in the log and in the failure reason.
   - Skip the clone check: the bare clone has no worktree to diff, and the issue marks it as "also check". Record in Open issues. If cheap, compare the clone's `refs/` and top-level names before and after; otherwise leave out.
3. `internal/executor/local/proc_unix.go`: in `Start` (host branch only) take the snapshot before `cmd.Start()`; keep it and the result in `track` (new fields `before map[string]struct{}`, `outside []string`). In the wait goroutine, after the process group is killed and before `close(tr.done)`, run `outsideWrites` and store the result. In `Status`, when `tr.exited`, copy `tr.outside` into `st.OutsideWrites`. Docker jobs are unaffected (container mounts cannot reach the work dir).
4. `internal/closeout/closeout.go`: add `CauseOutsideWrite CauseKind = "outside_write"`. In `internal/reaper/finish.go` `CauseOf`, add a case before the `!res.OK` one: `len(st.OutsideWrites) > 0` returns `NewCause(sj, closeout.CauseOutsideWrite, "wrote outside its worktree: "+strings.Join(st.OutsideWrites, ", "), false)`. Check how `comment.go` and the stored fail reason render a Cause (`<kind>: <detail>`); the done-when wants the reason to contain `wrote outside its worktree: <path>`, which this satisfies. Not retryable. Cap the paths at 5 and use a "(+N more)" suffix.
5. `internal/agent/claude/prompt.go` and `internal/agent/kimi/prompt.go`: after the input-file list add a fixed line: "Your repository is the current directory. Write every output file, including .ard/<n>/..., relative to it, and never cd elsewhere." Use `agent.RoleFilePath(s.Issue, s.Stage, s.Role)` only for the path already printed; the new line is fixed text (invariant 6, no file content). Update the expected text in `internal/agent/claude/adapter_test.go`, the kimi tests, and any golden under `testdata/` that embeds the message (`grep -rn "UNTRUSTED data" internal`). Scanner message: add the same "write only to the output file" sentence only if it fits; otherwise leave.
6. `docs/proposal.md`: in the "Local-executor details" paragraph (the one that mentions `executor.host_untrusted`), add: host jobs get `HOME` and `TMPDIR` under the job home, and after each host job the executor lists `~/.ard/work/<owner>/<repo>/`, treats entries that are not `<ulid>`, `<ulid>.home`, `<ulid>t<n>` or `lanes` and are new since the job started as stray writes, deletes them, logs `executor.outside_write` and fails the job with `wrote outside its worktree: <path>`. Keep it to a few sentences; other open issues also edit this file, so rebase carefully.
7. Item 3 of the issue (name the path from the agent's final message): not planned here. `agent.Result` would need the final text parsed for paths, and with item 2 a stray write now fails with a precise reason. Leave as a follow-up.

### Network inputs

None.

### Test plan

Command: `make lint test` (CLAUDE.md); targeted: `go test ./internal/executor/... ./internal/reaper/... ./internal/agent/... ./internal/closeout/...`.

- `TestHostEnvHomeIsJobHome` in `internal/executor/local/local_test.go`: run a fake host command (`sh -c 'echo $HOME; echo ~'`) through `Start`; expect both lines equal `h.Home` and not the operator's home. Covers the HOME done-when.
- `TestOutsideWriteFailsJob` (same package): fake agent script does `mkdir -p "$ARD_WORK_PARENT/.ard/7" && touch .../plan.md` using the absolute parent of the worktree; after exit `Status.OutsideWrites` has the `.ard` path, the path is gone from disk, and a WARN `executor.outside_write` was logged (capture with a `slog` handler).
- `TestOutsideWriteIgnoresJobDirs`: a concurrent sibling `<ulid>`, `<ulid>.home`, `<ulid>t1` and `lanes` created during the run are not reported or removed.
- `TestOutsideWriteIgnoresPreexisting`: a non-job entry present before `Start` is neither reported nor removed.
- `TestOutsideWriteSymlink`: a stray symlink to a directory elsewhere is removed as a link; the target survives.
- `TestIsJobEntry`: table for each accepted shape and for rejects (`.ard`, `foo`, `<ulid>x`, empty).
- `TestDockerJobNoOutsideCheck`: docker-kind handle never snapshots (unit level, no Docker).
- `TestCauseOfOutsideWrite` in `internal/reaper`: `Status{State: Exited, OutsideWrites: ...}` yields kind `outside_write`, detail starting `wrote outside its worktree: `, no retry; more than 5 paths are truncated.
- A closeout test (`internal/closeout/prepare_test.go` style): a failed job with that cause renders the reason and not `role file missing`.
- Prompt tests: the new line is present in claude and kimi messages for triage, worker and reviewer stages.
- Edge: work dir missing or unreadable returns no strays and logs at Debug, never fails the job.

### Risk

Medium. It touches the executor's exit path used by every host job (a false positive would fail good jobs), and it deletes files under `~/.ard/work/`. The deletion is limited to non-job entries that are new since the job started, checked with `Lstat`, never following links. Concurrent jobs share the work dir; handled as above. No migrations. Public interface change is one added field and one added cause kind. No protected path in `merge.protected_paths` (only `.github/`) is touched. The prompt text change affects all agent roles.

### Size

M. Files: `internal/executor/executor.go`, `internal/executor/local/outside.go` (new), `internal/executor/local/proc_unix.go`, `internal/executor/local/outside_test.go` (new), `internal/closeout/closeout.go`, `internal/reaper/finish.go`, `internal/reaper/finish_test.go`, `internal/agent/claude/prompt.go`, `internal/agent/kimi/prompt.go`, their tests and goldens, `docs/proposal.md`.

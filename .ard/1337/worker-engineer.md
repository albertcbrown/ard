---
role: engineer
status: done
attempt: 1
---
When an agent exits successfully but has not written its role file, the executor resumes its session once with a fixed instruction to write it, then closes out as usual. A report still missing after that fails with a clearer message. Starter reviewer prompts and the lint fixture are also updated, as the plan describes.

## Changes
- Agent spec, Claude adapter, `agentjob` (`Nudge`, `ResumeCommand`): resumable sessions and the one-shot nudge. A parse error on the nudge's output now keeps the first run's result.
- Local executor `Restart`; reviewer, triage and worker loops call `Nudge` before close-out.
- `closeout/prepare.go`: clearer "role file missing" text; the `labels` import moved to its own group.
- Starter reviewer prompts, starter-drift data, Makefile lint scope.
- Tests: `executor/local/restart_test.go` (new), `executor/workspace/home_test.go` (new), one nudge test in each of the reviewer, triage and worker loops, a parse-error test in `agentjob`.

## Testing
Ran `go test` on `agentjob`, `closeout`, `worker`, `reviewer`, `triage`, `executor/local` and `executor/workspace`: all pass. `make lint` printed only dependency download lines.

## Review findings
- `proc_unix.go:81` (blocking): fixed. New local-executor tests cover restart of an exited job (logs appended, deadline is the time left), a timed-out job and an unknown job (`ErrNoRestart`), and a failed Start restoring the track. Each of the three loops has a test showing one nudge before close-out.
- `worker/run.go:455`: not changed. Every worker agent step (first and fix) has its role file scrubbed first and must write it, so nudging each one is right. A comment says so. Tests cover a nudge when the file is missing and none when it exists.
- `agentjob/nudge.go:142`: fixed. A parse error keeps the original result. Added a test.
- `claude/adapter.go:90`: the session lives in the job home's config dir, not the worktree, and `Remove` deletes the home with the job. `home_test.go` asserts the config dir is outside the worktree. I did not add redaction coverage for those files, because close-out does not read them.
- `closeout/prepare.go:8`: fixed. The import is moved.

## Open issues
- Reaper adoption after a controller restart does not nudge, as the plan documents.

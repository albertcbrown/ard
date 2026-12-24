---
role: engineer
status: done
attempt: 1
---
When an agent exits successfully but has not written its role file, the loops now resume its session once with a fixed controller-written instruction, then close out as usual. The failure message is clearer, the starter reviewer prompts state the last step explicitly, and `make lint` no longer parses the broken test fixture.

## Changes
- `internal/agent`, `internal/agent/claude`: `Spec.KeepSession`, `ResumeSession`, `ResumeMessage`, an optional `Resumer` interface, and `--resume=<id>` in the Claude adapter. `--no-session-persistence` is dropped only when a session is kept or resumed. Kimi does not implement `Resumer`, so it is skipped.
- `internal/executor`: optional `Restarter` interface and `ErrNoRestart`. The local executor implements `Restart` (appends to the logs, uses the time left of the deadline). The Kubernetes executor does not, so the nudge is skipped there.
- `internal/agentjob/nudge.go` (new): `Nudge` runs only after exit 0 with an OK result and a session id, no role file, enough time (1 min) and budget left. It allows at most 5 turns and one nudge, merges usage, cost and turns into the result, and logs `closeout.role_file_nudge` (written, still_missing, skipped, error). It never reads chat output and never fails the job. `AgentCommand` now keeps the session.
- Reviewer, triage and worker loops call `Nudge` between parse and close-out. The reaper's adoption path does not nudge.
- `internal/closeout/prepare.go`: the missing-file reason now keeps the `role file missing` prefix and adds the path and the `ard:executor:failed` retry hint.
- Four starter reviewer `prompt.txt` files: explicit last-action sentence. `.ard/reviewers/` is untouched.
- `Makefile`: `lint` and `fmt` run gofmt over non-testdata Go files, so the fixture `_x.go` no longer prints a parse error (it was gofmt, not go vet).

## Testing
Ran `make lint` (clean) and `go test` for agent, agentjob, closeout, executor, reviewer, triage, worker, roles, reaper, docscheck, servecmd, starterdrift and initcmd; all pass. Added `internal/agentjob/nudge_test.go` (one nudge, written, still missing, every skip case, start error, usage merge, log outcomes), a Claude resume argv test, a closeout message test and a starter prompt test.

## Open issues
- Not covered by tests: the local executor `Restart` itself, and the loops calling `Nudge` (only `Nudge` is tested with a fake executor).
- Worker: the nudge runs after every agent step, not only the final one, because the final step is not known at that point.
- Sessions are now kept in the per-job config dir for agent jobs. I did not check whether close-out allow paths or redaction cover those files.
- The Docker-kind local executor shares `Restart`, but it is untested.
- The plan's overlapping open issues (#1251, #1256, #1292, #1319) may conflict on merge.

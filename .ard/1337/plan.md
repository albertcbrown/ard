# Plan for #1337

## Implementation

### Steps
1. `internal/agent/agent.go`: add to `Spec` two new fields: `ResumeSession string` (session id to continue; "" = fresh run) and `KeepSession bool` (keep the CLI's session on disk so it can be resumed). Extend `Validate` so `ResumeSession` must match `^[A-Za-z0-9-]{1,128}$` and is forbidden for `StageScanner`. Add a new optional interface `Resumer { CanResume() bool }`; a helper `agent.CanResume(a Adapter) bool` returns false for adapters that do not implement it. `Result.SessionID` already exists.
2. `internal/agent/claude/adapter.go` (`Command`, line ~83): emit `--no-session-persistence` only when `!s.KeepSession && s.ResumeSession == ""`. When `ResumeSession != ""` add `--resume=<id>` and use the fixed resume message as the user message instead of `userMessage(s)` (new `Spec.ResumeMessage`, set by the controller only; never derived from issue text). Keep every isolation flag, the same `--max-turns` and `--max-budget-usd`. Add `func (a *Adapter) CanResume() bool { return true }`. Check the pinned CLI (`claude.TestedVersion`) accepts `--resume` with `-p`; adjust the flag spelling to match the CLI's help if not.
3. `internal/agent/kimi/adapter.go`: no change, it does not implement `Resumer`, so the nudge is skipped for it (log `closeout.role_file_nudge` with `outcome=skipped`, `reason=no_resume`).
4. New `internal/agentjob/nudge.go`: `func Nudge(ctx, d NudgeDeps, h executor.Handle, st executor.Status, res agent.Result) (executor.Handle, executor.Status, agent.Result, bool)`. `NudgeDeps` holds the executor, `*agent.Registry`, `*config.Resolved`, `config.Role`, stage, issue, the parse function, the credentials (`modelauth.Set`), the poll interval, the stopping channel, a logger. Rules, in order:
   - Run only when `st.State == executor.Exited && st.ExitCode == 0 && res.OK && res.SessionID != ""`. TimedOut, Gone, killed, non-zero exit and `!res.OK` never nudge.
   - Skip when the adapter is not a `Resumer`.
   - Skip when the role file `agent.RoleFilePath(issue, stage, role)` exists in `h.Worktree` (stat only; close-out still validates it).
   - Remaining limit: compute `left = h.Deadline - now`; skip when `left < 1 minute` (a `minNudgeTime` constant). Turns: build the spec with `MaxTurns = min(role turns, 5)` (nudge needs a few turns only) and `MaxBudgetUSD` = the job's budget minus `*res.CostUSD` (skip if <= 0). So the nudge is inside the job's time, turn and budget limits.
   - Build the command with a new `agentjob.ResumeCommand(...)` (sibling of `AgentCommand` in `internal/agentjob/command.go`) using `ResumeSession: res.SessionID` and `ResumeMessage`: "Write your report to `.ard/<n>/<stage>-<role>.md` now. Make no other changes." (a constant built with `agent.RoleFilePath`; `<stage>` is the label stage). Call `Executor.Start` on the same handle, then `agentjob.Wait`, then the same parse function the loop uses. Handle the stdout/log file being appended, not truncated, by the executor; check `internal/executor/local/local.go` `Start` for a second Start on a handle that has already exited and allow it (relax any "already started" guard) and the Kubernetes executor in `internal/executor/kube/kube.go`: if it cannot restart a job, return a sentinel `executor.ErrNoRestart` and Nudge treats it as a skip.
   - Merge results: usage and cost add (`agent.Usage.Add`), `Turns` add, SessionID kept, so `reaper.StepUsageOf` counts the nudge.
   - Log `closeout.role_file_nudge` (slog) with job, issue, stage, role, and outcome `written`, `still_missing`, `skipped` or `error`. Any Nudge error is logged and the original st/res are returned: the nudge never fails a job itself.
   - Never read the agent's chat output for the report; only the file is used.
5. Call `agentjob.Nudge` once, between the Wait/Parse and `finish`/`Finisher.Finish*`, in `internal/reviewer/run.go` (after `d.Parse`, before `rc.HeadMoved`), `internal/triage/run.go` (before line ~122) and the single-agent step of `internal/worker/run.go` (before the `FinishWith` at ~1107; for a worker the nudge applies to the final agent step only, and the file is the worker's role file). Set `KeepSession: true` in `agentjob.AgentCommand` for non-scanner stages so the first run is resumable. Reaper adoption after a controller restart (`internal/reaper/reaper.go:380`) does not nudge (documented limitation; it fails as today).
6. `internal/closeout/prepare.go` (`readResult`, ~line 370): replace the reason "role file missing" with: "the agent finished without writing its report to `<path>`; remove `ard:executor:failed` to retry". Check `internal/closeout/comment.go` and the tests that match the string "role file missing" (grep) and update them; if a cause constant relies on that text, keep the machine-readable cause unchanged. Retry hint text must match what labels.go uses for `ard:executor:failed` (`internal/labels/labels.go`).
7. Starter prompts: edit `internal/roles/reviewers/eng-review/prompt.txt`, `license-review/prompt.txt`, `product-manager-review/prompt.txt`, `security-review/prompt.txt`. Make the final step: "Your last action is writing the file with your editor tool. Printing the report in chat is not enough." Do not touch `.ard/reviewers/` (human-owned; refreshed by `ard init`). Update the starter drift fixtures/hashes the same way the existing starter drift check (`internal/starterdrift`, #1264) expects; run its test to see what must be regenerated.
8. Lint fixture: first reproduce. `go vet ./...` normally ignores `testdata` dirs and files starting with `_`, so find who parses `internal/roles/testdata/docs/skips/src/_x.go` (run `make lint`, and `golangci-lint`/`staticcheck` if configured in the Makefile or CI). If a tool outside `go vet` is parsing it, exclude `internal/roles/testdata` there; if `make lint` is already clean, say so in the PR and only keep the test that proves it. Do not change the fixture's meaning: the roles docs scanner tests (`internal/roles`) must still pass. Prefer an exclude path over renaming the fixture; if renaming, give it a `//go:build ignore`-free name that Go tools skip (the docs scanner test must still see it).

### Network inputs
None.

### Test plan
Run `make lint test` (go test ./...). New tests use a fake executor, no network.
- `internal/agentjob/nudge_test.go`:
  - `success_no_file_one_nudge`: exit 0, `res.OK`, no role file → exactly one `Start` with the resume argv and the fixed message; fake writes the file on that Start → returns written; the caller closes out normally.
  - `still_missing_after_nudge`: the fake writes nothing → exactly one nudge (no second); close-out then fails with the new message (test in `internal/closeout`).
  - `file_present_no_nudge`.
  - `no_nudge_on_error_timeout_killed`: table with non-zero exit, `executor.TimedOut`, `executor.Gone`, `!res.OK`, empty SessionID.
  - `adapter_cannot_resume_skips` (kimi adapter or a fake without `Resumer`).
  - `out_of_time_skips` (deadline under one minute) and `out_of_budget_skips`.
  - `usage_adds_up`.
  - `start_error_keeps_original_result`.
  - Log line `closeout.role_file_nudge` is emitted with each outcome.
- `internal/agent/claude/adapter_test.go`: resume argv has `--resume=<id>`, keeps the isolation flags, omits `--no-session-persistence`; fresh run keeps it unless `KeepSession`; invalid `ResumeSession` fails with `ErrInvalidSpec`; scanner with `ResumeSession` fails.
- `internal/reviewer/run_test.go` (and triage/worker equivalents): the loop calls the nudge once before close-out.
- `internal/closeout/prepare_test.go`: message text for a missing file contains the path and the retry hint; a malformed file keeps its old reason.
- Starter drift test passes with the new prompt text; a test that every `internal/roles/reviewers/*/prompt.txt` contains the "last action" sentence.
- Lint: `make lint` prints nothing on a clean tree.

### Risk
Medium. It adds a step to the job lifecycle (restart of an exited job on the same handle) across three loops and two executors, changes the Claude adapter's session persistence (session transcript now stays in the per-job config dir, which must be cleaned with the job and kept out of commits; check `internal/closeout` allow paths and redaction cover it), and edits the shared close-out failure text. Not a protected path per se, but `.ard/reviewers/` must not be edited. No migrations. Concurrency: the nudge runs in the same goroutine and pool slot as the job, so no new locking. Overlaps with open #1325 (closeout tests), #1293 and #1265 (starter drift), #1319 (executor/worker run path); merge order may matter.

### Size
L. Files: `internal/agent/agent.go`, `internal/agent/claude/adapter.go` (+ tests), `internal/agentjob/command.go`, `internal/agentjob/nudge.go` (new) and test (new), `internal/reviewer/run.go`, `internal/triage/run.go`, `internal/worker/run.go`, `internal/executor/local/local.go` and `internal/executor/kube/kube.go` (restart support, if needed), `internal/closeout/prepare.go` and its tests, four `internal/roles/reviewers/*/prompt.txt`, starter-drift data, the lint config or fixture, and `docs/proposal.md` / docs check if it describes close-out (the docs check runs in `make test`).

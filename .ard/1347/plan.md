# Plan for #1347

## Implementation

### Steps
1. Edit `internal/agentjob/nudge_test.go` (existing; no production change). Add `TestNudgeMessage`, a table-driven test calling `NudgeMessage(stage, role string, issue int) string` directly. Reason: the scanner needs a test that names the function.
2. In the same file add `TestResumeCommand`, calling `ResumeCommand(reg, cfg, role, stage, n, budget, maxTurns, untrusted, h, creds, session, msg)` directly. Reuse the existing helpers `newNudgeEnv`, `resumeSpy`, `mustReg` and `modelauth.Set`. Build the inputs from `e.d` (`Agents`, `Cfg`, `Role`, `Creds`) and `e.h`, and read the captured `agent.Spec` from `e.spy.got`.
3. Run `go test ./internal/agentjob/`, then `make lint test`.

### Network inputs
None.

### Test plan
File: `internal/agentjob/nudge_test.go`.
- `TestNudgeMessage`, table-driven:
  - stage `review`, role `eng-review`, issue 7 gives ``Write your report to `.ard/7/review-eng-review.md` now. Make no other changes.``
  - stage `triage`, role `engineer`, issue 1347 gives the same sentence with path `.ard/1347/triage-engineer.md`.
  - Assert the message contains no text beyond the path (a fixed template).
- `TestResumeCommand`:
  - Success: call with budget 1.5, maxTurns 5, session `sess-1`, msg `hello`. Expect a nil error and a non-empty `Argv`. Expect the spec seen by the spy to have `KeepSession` true, `ResumeSession` `sess-1`, `ResumeMessage` `hello`, `MaxTurns` 5, `MaxBudgetUSD` 1.5, and `Stage`, `Role` and `Issue` matching the inputs.
  - Failure, no credential: pass an empty `modelauth.Set`. Expect an error satisfying `errors.Is(err, modelauth.ErrNoCredential)`, and the spy not called.
  - Failure, unknown agent: use a role whose `Agent` is not registered. Expect an error.
- Command: `go test ./internal/agentjob/ -run 'TestNudgeMessage|TestResumeCommand' -cover`, then `make lint test`.

### Risk
Low. Only a test file changes: no public interface, no protected path, no migration, no concurrency.

### Size
S (about 60 lines, near the S/M boundary). Files touched: `internal/agentjob/nudge_test.go`.

# Plan for #1318

## Implementation

### Steps
1. `internal/closeout/closeout.go` (`Closer.advance`, ~line 560-586): move the `c.dependencies(ctx, rec)` call to just before `c.finish(ctx, rec)`, i.e. after the `PhaseCommented` save. The plan is already on main by then (`PhaseCommitted`), which is what `deps.Runner.Run` reads. Remove the call after `c.wake(rec)`. Order becomes: links, then labels (`:done`) and job completion in `finish`, then the `PhaseClosed` save, then `c.wake`. `dependencies` already swallows and logs errors, so a failed link still never fails the close-out. It must stay idempotent because `ResumeJob` can re-enter `advance` after a crash before the phase is saved; the runner already keeps links in `issue_deps` and posts a comment only when the set changes, so confirm that with a test (step 5).
2. `internal/closeout/wake.go`: update the doc comments on `wake` and `dependencies` to state the order (links, `:done`, wake). No signature change.
3. `internal/triage/fanin.go` (`tick.fanIn`, where `busy` is built from `Store.RunningJobs`): also mark `busy[j.Issue]` for each job from `Store.OpenCloseouts(ctx)` with `Stage == stageTriage`. That is a second guard so the gate waits (`rTriageRunning`) while a triage job is still closing. Wrap the error like the existing `RunningJobs` one.
4. `internal/worker/candidates.go` (~line 31, `RunningJobs` loop): also skip an issue that has an open close-out for a triage job (same `OpenCloseouts` call), so the claim honours "a running triage job" through close-out. `internal/triage/deps.go` (`blockerGate`): for the start decision only, read blockers live with `t.l.d.Reader.BlockedBy` instead of the mirror (the mirror can miss link changes, #1279). Keep the per-tick cache in `blockersOf` for cycle detection, and don't disturb the work #1279 and #1269 do in the mirror and `deps.go`.
5. Tests (below). Update `docs/proposal.md`: "Suggested dependencies (#757)" (line ~301) and the triage gate section state the order links, then `:done`, then wake; the Worker step 1 claim text (line ~374) says a triage job still closing also blocks a claim. Run the docscheck tests, since `internal/docscheck` checks docs.

### Network inputs
None.

### Test plan
Command: `make lint test` (targeted: `go test ./internal/closeout ./internal/triage ./internal/worker ./internal/docscheck`).
- `internal/closeout/closer_test.go` or `wake_test.go`, `TestCloseoutDependenciesBeforeDoneAndWake` (new): an engineer close-out with a `Dependencies` hook and `Wake` that both append to one event list, plus a fake that records label adds. Expect order: deps call, then `ard:triage:engineer:done` add, then wake.
- Same file, `TestCloseoutDependenciesFailureDoesNotFail` : the hook logs and the close-out still ends `done` with the label and wake present.
- Same file, resume: crash after deps and before `finish` (effect failure), resume runs deps again without a duplicate comment or link.
- Dry-run and non-engineer or non-done outcomes still skip or log only as before (existing tests must pass).
- `internal/triage/fanin_test.go` or `gate_test.go`, `TestGateWaitsWhileTriageCloseoutOpen` (new): the issue has all roles `:done`, no blockers, and a triage job with an open close-out phase. Expect verdict wait (`triage-running`) and no worker label. After the close-out is closed, expect `start`.
- `internal/triage/gate_test.go`, end-to-end with the fake: `require_approval: false`, engineer close-out whose blockers are open, triage woken immediately by the Wake hook. Expect no `verdict=start`. Also: the mirror shows no blockers but the live `BlockedBy` has an open one; expect wait.
- `internal/worker/candidates_test.go`: a new case "triage job in close-out" next to "running triage job"; expect not claimed.

### Risk
Medium. It changes ordering in controller close-out code that every triage job passes through. The gate and claim changes are small additive checks. No migration, no public interface, no protected paths (nothing under `.ard/` config or `.github/`). Concurrency: `advance` holds the job lock, and `deps.Runner.Run` now runs before the issue is released, so the close-out takes a few seconds longer. A failure there is logged and ignored. #1279 and #1269 touch nearby files (`internal/triage/fanin.go`, `internal/deps`, `internal/mirror`), so expect small merge conflicts.

### Size
M (about 150-250 changed lines with tests and docs). Files: `internal/closeout/closeout.go`, `internal/closeout/wake.go`, `internal/closeout/wake_test.go`, `internal/triage/fanin.go`, `internal/triage/deps.go`, `internal/triage/gate_test.go` (or `fanin_test.go`), `internal/worker/candidates.go`, `internal/worker/candidates_test.go`, `docs/proposal.md`.

# Plan for #1110

## Implementation

### Steps

Order keeps `go build ./...` green after each step. Run `make lint test` at the end.

1. **Default interval 15m → 1m.** `internal/config/defaults.go:29` (`defaultIntervalTriage = Duration(1 * time.Minute)`), the comment `// default 15m` at `internal/config/types.go:48`, `defaultInterval` in `internal/triage/loop.go:29` (used by `(*Loop).Interval`), `docs/proposal.md:497` (`triage: 1m`, the intervals line) and `docs/site/configuration.md:78`. Do NOT edit `.ard/config.yaml` (line 20 comment says `15m`): agents may not change it; a maintainer changes that one comment by hand. Also grep other docs/tests for the old default (`grep -rn "triage.*15m" docs internal`) and update `internal/config` defaults test. Note #1104 and #1109 touch `internal/config`: keep this edit minimal.
2. **Mirror carries creation time.** `internal/mirror/mirror.go`: add `CreatedAt time.Time` to `Item`, set it in `fromIssue` (new line). Add a new exported helper `func (it Item) Issue() github.Issue` (new) converting back (Number, Title, Author, Body, State, StateReason, Labels, Assignees, IsPR, CreatedAt, UpdatedAt, ClosedAt). Check `internal/mirror/mirrortest` and poller tests build. Reason: ticks need `candidate.issue.CreatedAt` (pool `Since`, ordering) without a live read.
3. **Cached identity.** `internal/triage/loop.go`: add `Self string` to `Deps`, plus a mutex-guarded `self` on `Loop`. `Tick` no longer calls `Reader.Identity`. If `self` is empty the tick starts one off-tick `env.Inflight.Go("triage:identity", ...)` (deduped by an `identityPending` flag, its own 30s timeout) that fills the cache, calls `offer(cfg, nil)` and returns nil. In `internal/servecmd` (where `triage.Deps` is built, find with `grep -rn "triage.Deps" internal/servecmd`) pass `Self` when already known at start-up.
4. **Tick guard on the mirror.** `Tick`: right after the config/lead/credential checks, `if !l.d.Mirror.Loaded() { l.offer(cfg, nil); return nil }` (Loaded is already the rule in `candidates`; move it first so nothing else runs). Stale handling stays in `runner.tick` (`internal/controller/scheduler.go`, `deps.Stale`): a stale mirror returns before `Tick`. Add a test that nothing is called.
5. **`enabledAt` from local data.** `internal/triage/intake.go` `enabledAt`: replace `Reader.SearchIssues` by a scan of `Mirror` (add `Items()`-style read if no all-items accessor exists; check `mirror.Candidates(mirror.Filter{})`) taking the max of `CreatedAt`/`UpdatedAt` over items; keep the `metaEnabledAt` store logic.
6. **Candidates decide from the mirror.** `internal/triage/candidates.go`: split `consider` into
   - `considerMirror(role, hit mirror.Item) (candidate, bool)` — runs on the tick, no reads: builds `hit.Issue()`, applies the open/PR/label/`excluded`/`heldBy` checks, the scanner-author shortcut (`strings.EqualFold(is.Author, t.self)`), and the local `Store.Admission` read for the non-lead "admitted" shortcut. Add to `candidate` a bool `needsGate` (new) for the human-issue path that needs timeline/permission.
   - `(l *Loop) admit(ctx, c candidate) (candidate, admitResult)` (new, in `run.go` flow, see step 8) — does the live `GetIssue`, re-checks the same conditions, then runs `judge`/`gate` (existing code from `consider`, moved) and handles `vRefuse`/`vRegate`/`vSkip`.
   Dependency checks in `deps.go` (`blockersOf`): remove the `Reader.BlockedBy` fallback on the tick path. If the mirror has not read the edges (`!BlockersKnown`), treat the issue as not ready this tick and `log.Info("triage.blockers_unknown")`; the mirror poller will fill them. (`mirrorBlockers` stays.)
7. **Sweep from the mirror, judgement off the tick.** `intake.go` `sweep`: build `found` from `Mirror.Candidates` (custom label: `Has: []string{label}`, open, non-PR; `all` mode: open items with `CreatedAt.After(enabledAt)`), applying `excludedFromSweep` as now. For each issue that needs `judge.decide` (timeline and permission reads) and the `AddLabels`/`refuse` that follow, dispatch `env.Inflight.Go("triage:intake:<n>", ...)` with its own 2m timeout, guarded by a per-issue in-flight set on `Loop` so a slow call is never doubled. The goroutine does a live `GetIssue` first and drops the work if the issue no longer matches. `sweep` therefore takes `env controller.Env`. No Reader call remains in the tick body.
8. **Fan-in gate off the tick.** `fanin.go` `fanIn`: select hits from the mirror as today, then for each hit (not already in flight) dispatch `Inflight.Go("triage:gate:<n>", ...)` running the existing `gateIssue` (live `GetIssue`, `ListTimeline`, `GetPermission`, `MainSHA`/`MainEntry`/`PlanExists`, label writes) with a 2m timeout. `mainLookup` (`inputs.go:111`) moves its per-tick cache to a short-TTL cache on `Loop` since the SHA is now resolved off the tick. The `Wake(controller.WakeStart, "workers")` call moves into the goroutine after it adds a worker label. `t.started` becomes an atomic or is removed. Keep `Approvals` updates the same.
9. **Claim re-read in the job.** `internal/triage/run.go` `run`: before step 1 add a live re-read with `context.WithTimeout(ctx, claimTimeout)` (new const, 1m): `GetIssue`, then `admit` (step 6) for `needsGate` candidates. If the live issue disagrees with the mirror (closed, PR, lost request label, has an excluded label, `heldBy`) log `triage.claim_dropped` (`reason`) and return; the deferred `slot.Release()` frees the slot and nothing is written. Use the live `Issue` for `agentjob.Snapshot` (so the agent sees fresh text, as today). Any later `ListComments`, `OpenIssues`, `Executor.Prepare` calls already run here with the job ctx; give `Prepare`'s repo-lock waits a bounded ctx if they have none.
10. **Repo-lock audit.** Confirm every `wtlock`/`gitx` fetch in `Deps.MainSHA`, `MainEntry`, `PlanExists`, `OpenIssues` (built in `internal/servecmd`) and `Executor.Prepare` honours ctx (`internal/wtlock/wtlock.go`, `internal/gitx`). Fix any subprocess started without ctx (`exec.CommandContext`). Reduce `(*Loop).TickTimeout` (`loop.go`) from 5m to 30s: a tick now does local reads only.
11. **Watchdog.** `internal/controller/scheduler.go` `runner.tick`: after computing `timeout`, start `time.AfterFunc(timeout+overrunGrace, ...)` (new `const overrunGrace = 30 * time.Second`) which logs once `log.Warn("loop.overrun", "loop", name, "tick", r.n, "elapsed", ...)` and calls new `r.c.recordOverrun(name, r.n, elapsed)`; `Stop()` it when `safeTick` returns. Surface in `internal/controller/status.go` (new field on the loop status, cleared on the next tick end) and render in `internal/ui` command center loop row (find via `grep -rn "recordTickEnd\|LoopStatus" internal`).
12. **Docs.** `docs/proposal.md` (triage loop: ticks from the mirror, live re-read inside the claimed job, `loop.overrun`), `docs/site/command-center.md` or `operations.md` for the overrun indicator.
13. **SIGUSR1 dump: leave out.** `internal/servecmd/wake_unix.go:15` already uses SIGUSR1 for wake; a dump needs a different signal and is a separate follow-up.

### Network inputs

None.

### Test plan

Command: `make test` (and `make lint`). Packages: `go test ./internal/triage ./internal/controller ./internal/mirror ./internal/config`.

- `TestTickMakesNoReaderCalls` (`internal/triage/loop_test.go`): loaded mirror with a pending issue, a human-issue and a `lead:done` issue; a fake Reader whose every method calls `t.Fatal`; run `Tick`; expect zero Reader calls (`Effects` may be called only from Inflight goroutines). Cover all/label/custom intake.
- `TestTickStaleOrUnloadedMirror` (`internal/triage`, plus `internal/controller/scheduler_test.go` for stale via `deps.Stale`): unloaded mirror → no claim, no offer demand, no Reader call.
- `TestClaimRereadsLiveInJob`: Reader counts `GetIssue` in the job goroutine after the slot is granted.
- `TestClaimMirrorDisagrees`: mirror says `ard:pending`/request label, live issue has it removed → job returns, slot released, no `CreateJob`, no label added.
- `TestLockHeldDoesNotDelayTick`: a Reader `GetIssue` or `MainSHA` that blocks until ctx is done in a job; a second `Tick` returns within a short time; the first job ends on its own timeout.
- `TestIntakeAndGateDedupe`: slow off-tick intake/gate for one issue is not started twice.
- `TestIdentityResolvedOnce`: `Identity` called at most once across many ticks, and never from `Tick`.
- `TestBlockersUnknownHolds`: mirror item with `BlockersKnown=false` is not claimed and no `BlockedBy` call is made.
- `TestWatchdogLogsOverrunOnce` (`internal/controller/scheduler_test.go`): a Loop whose Tick blocks past timeout+grace (use short injectable grace) logs `loop.overrun` exactly once; another loop keeps ticking; status shows the overrun.
- `TestDefaultTriageInterval` (`internal/config`): default is 1m; `Loop.Interval(nil)` is 1m.
- `internal/mirror`: `Item.Issue()` round-trips `CreatedAt`.
- Existing triage tests (`harness_test.go`, `gate_test.go`, `intake_test.go`, `fanin_test.go`, `mirror_test.go`) assume synchronous sweep/gate and live reads in the tick: update the harness to wait for Inflight drain and to seed the mirror. Failure cases: Reader error in the gate goroutine logs and leaves labels unchanged; `ErrNotFound` removes from `Approvals`.

### Risk

High-medium. The triage loop is the entry of the whole pipeline; sweep and fan-in change from synchronous to off-tick goroutines (concurrency, de-duplication, shutdown via `Inflight`). A stale mirror now means a slot may be briefly held before a live re-read drops the claim. Security-sensitive: admission (timeline/permission checks) must still run before any claim of a human-authored issue; keep the `gate` logic unchanged and only relocate it. No migrations. Public interfaces: `triage.Deps` gains `Self`; `mirror.Item` gains `CreatedAt` and `Issue()`. No `merge.protected_paths` entry is touched (docs, `internal/`).

### Size

L (roughly 1,500 to 2,500 changed lines, mostly test updates). Files: `internal/config/defaults.go`, `internal/config/types.go`, config defaults test, `internal/mirror/mirror.go` (+test), `internal/triage/{loop,candidates,deps,intake,fanin,inputs,run}.go` and their tests (`harness_test.go`, `gate_test.go`, `intake_test.go`, `fanin_test.go`, `mirror_test.go`, `loop_test.go`), `internal/controller/{scheduler,status}.go` (+tests), `internal/ui` (overrun indicator), `internal/servecmd` (Deps.Self wiring), `docs/proposal.md`, `docs/site/configuration.md`, `docs/site/command-center.md` or `operations.md`.

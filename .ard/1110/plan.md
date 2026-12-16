# Plan for #1110

> **Scope narrowed (owner, 2026-12-15).** This issue now covers steps 1, 11 and 12 only: the 1m triage default, the `loop.overrun` watchdog with its command-center indicator, and their docs and tests. Steps 2 to 10 (the mirror-only tick) moved to #1171 (a: steps 2 to 5), #1172 (b: steps 6 and 9) and #1173 (c: steps 7, 8 and 10) and are out of scope here; their tests in the test plan move with them. Step 12's proposal text describes only what this issue ships. Review this issue against steps 1, 11 and 12, `TestWatchdogLogsOverrunOnce` and `TestDefaultTriageInterval`.

## Implementation

Scope: only the 1m triage default and the `loop.overrun` watchdog (owner narrowing; the mirror-only tick is #1171, #1172, #1173). Main does not yet contain either change (PR 1129 holds an earlier version); the worker implements it on its branch, reusing PR 1129's work where it applies.

### Steps

Order keeps `go build ./...` green after each step. Run `make lint test` at the end.

1. **Default 15m to 1m.** `internal/config/defaults.go:31` (`defaultIntervalTriage = Duration(1 * time.Minute)`); the comment `// default 15m` at `internal/config/types.go:48`; `defaultInterval` at `internal/triage/loop.go:29` (fallback in `(*Loop).Interval`); `docs/site/configuration.md:78` (`intervals.triage` row); `docs/proposal.md:277` ("every 15 minutes by default"), `:497` (`triage: 15m` in the intervals line) and `:549` ("triage every 15 min"). Update the resolved-config golden and any default assertion (`grep -rn "Triage" internal/config/*_test.go internal/triage/*_test.go`; the `15m` hits in `internal/config/load_test.go:318,431` are unrelated and stay). Do NOT edit `.ard/config.yaml`: its comment already says 1m.
2. **Watchdog in the scheduler.** `internal/controller/scheduler.go` `(*runner).tick`: after `ctx, cancel := context.WithTimeout(workCtx, timeout)` and before `safeTick`, start `wd := time.AfterFunc(timeout+overrunGrace, func(){ ... })` and `defer wd.Stop()` (stop it right after `safeTick` returns). Add `var overrunGrace = 30 * time.Second` (new, a var so tests can shorten it). The callback logs once `log.Warn("loop.overrun", "loop", name, "tick", r.n, "elapsed", time.Since(start).String())` and calls new `r.c.recordOverrun(name, r.n)`.
3. **Record it.** `internal/controller/controller.go`: add `Overrun bool` to `TickInfo` (line ~326); new `(*Controller) recordOverrun(loop string, n int)` sets it under `c.mu` only if `t.Count == n` and the tick has not ended; `recordTickStart` and `recordTickEnd` clear it. A late timer that fires after the tick ended must not set it (check `t.End.Before(t.Start)` or a per-tick flag).
4. **Snapshot.** `internal/snapshot/snapshot.go`: `TickView` gains `Overrun bool` (line ~189), copied from `TickInfo` where `Ticks` is built (~line 490).
5. **Command center.** `internal/ui/view.go` `countdown` (line 577): take the overrun into account so a loop with `t.Overrun` and `running` renders `overrun` instead of `running` (callers at `timeline.go:196`, `masterdetail.go:310`, `detail.go:187`, `view.go:479`, `stages.go:157`, `calm.go:88` already pass the `TickView`, so checking `t.Overrun` inside `countdown` needs no signature change). Check `masterdetail.go:310` column width for the longer word.
6. **Docs.** `docs/site/command-center.md` (Next tick line, ~line 49): the row shows `overrun` when a tick has run past its timeout plus 30s, with a `loop.overrun` warning in the log. `docs/proposal.md`: one sentence in the scheduler section on the watchdog (it only reports; it does not cancel the tick).
7. **Not in scope:** mirror-only tick, cached identity, `TickTimeout` change, repo-lock audit (#1171 to #1173) and the SIGUSR1 goroutine dump (`internal/servecmd/wake_unix.go` already uses SIGUSR1 for wake; needs a follow-up).

### Network inputs

None.

### Test plan

Command: `make lint test`; targeted `go test ./internal/config ./internal/controller ./internal/snapshot ./internal/ui ./internal/triage`.

- `TestWatchdogLogsOverrunOnce` (`internal/controller/scheduler_test.go`): shorten `overrunGrace` and the tick timeout; a Loop whose `Tick` blocks ignoring ctx past timeout+grace; capture logs; expect exactly one `loop.overrun` line with loop, tick and elapsed; `tickOf(c, name).Overrun` true while blocked; a second loop keeps ticking; after the tick is released `Overrun` is false.
- `TestNoOverrunForFastTick` (same file): a tick that finishes in time logs no `loop.overrun`; a stopped timer never fires.
- `TestDefaultTriageInterval` (`internal/config`): default `Intervals.Triage` is 1m; `(*triage.Loop).Interval(nil)` is 1m (`internal/triage`).
- `TestCountdownOverrun` (`internal/ui/ui_test.go`, next to the case table at line ~625): `TickView{Overrun: true}` with running renders `overrun`; without it `running`.
- Snapshot test (`internal/snapshot/snapshot_test.go`): `TickInfo{Overrun: true}` appears as `TickView.Overrun`.
- Update the config golden and any UI golden that shows the triage interval. Edge: a late `AfterFunc` firing after tick end sets nothing.

### Risk

Low. A timer and a flag; the watchdog only logs and marks status and never cancels a tick. The 1m default makes triage poll 15 times more often, which adds GitHub reads until the mirror-only tick lands (#1171 to #1173), so note that in the PR. Public interfaces: `controller.TickInfo` and `snapshot.TickView` gain a field. No `merge.protected_paths` file is touched. Open lint issues touching `internal/config` or `internal/ui` may conflict slightly.

### Size

M (about 150 to 250 changed lines including tests and goldens). Files: `internal/config/defaults.go`, `internal/config/types.go`, config tests and golden, `internal/triage/loop.go` (+ test), `internal/controller/{scheduler,controller}.go` (+ `scheduler_test.go`), `internal/snapshot/snapshot.go` (+ test), `internal/ui/view.go` (+ `ui_test.go`), `docs/proposal.md`, `docs/site/configuration.md`, `docs/site/command-center.md`.

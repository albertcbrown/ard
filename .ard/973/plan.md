# Plan for #973

## Implementation

### Steps

Parts 1 to 3 are on main: `internal/mirror` (`Mirror`, `Poller`), `effects.WithMirror` (`internal/effects/mirrored.go`, `ChangeHook` is nil), and `servecmd.mirrorTicker`. Build on those. Do not build parts 5 or 6 (loops reading candidates from the mirror; PR mirror).

1. **`internal/mirror/events.go` (new): change events.**
   - `type Event struct { Number int; Kind string; Added, Removed []string; State, Reason string; IsPR bool }`. `Kind` is `"labels"`, `"state"`, `"blocker"` or `"new"`.
   - `func (m *Mirror) Subscribe(fn func(Event))`. Subscribers are held under `mu`; events are always delivered after `mu` is released, in order, on the caller's goroutine. A subscriber must not block.
   - In `mirror.go`, make `Apply`, `Replace`, `upsert`, `AddLabels`, `RemoveLabel`, `SetState`, `SetBlockers` and `AddBlocker` collect events by diffing the old and new `Item` (labels added or removed, state or reason change, blocker edge set change). They emit after unlocking. Emit nothing when nothing differs. A write-through followed by the poll that reports the same data then yields no second event. `upsert` returns early when `updated_at` is not newer; keep that and emit nothing for it.
   - The mirror itself is the one emitter, so every poll delta and every write-through (via the existing sink methods) is covered. Leave `effects.ChangeHook` as is (nil). Do not emit during the initial load (`!Loaded()`), so start-up does not wake everything; the loops' own ticks cover that.
   - Also add `func (m *Mirror) Waiting() []Item` or reuse `Open()` filtered by the caller. Use `Open()`: no new API.
2. **`internal/mirror/stale.go` (new): staleness.**
   - `type Staleness struct{ ... }` with `NewStaleness(m *Mirror, started time.Time, now func() time.Time)`.
   - `func (s *Staleness) Check(interval time.Duration) (stale bool, changed bool)`. `stale = now − max(m.LastPoll(), started) > 3*interval`. The `max` with `started` means the first poll gets 3 intervals after start-up before claims are blocked. `changed` is true only on a transition. A mutex guards the last state, so the log fires once per transition.
   - `func StaleAfter(interval time.Duration) time.Duration { return 3 * interval }` (90 s by default).
3. **`internal/controller/deps` + `scheduler.go`: the claim gate.**
   - Add `Deps.Stale func(cfg *config.Resolved) (stale, changed bool)` (nil means never stale; check the `Deps` struct in `controller.go`).
   - In `runner.tick` (`internal/controller/scheduler.go`, the `if r.loop.Claims()` block), after the kill-switch check passes, call `Stale`. When it reports stale, return `r.nextWait(nil)` without ticking, so no claim, scanner filing, stale close or merge starts. Running jobs and in-flight close-outs are unaffected. This is not a `PauseState`: leave `recordPause` and the pause file, status and kill-switch code unchanged.
   - Log `mirror.stale` (Warn, once, with `last_poll` and `age`) when `changed && stale`, and `mirror.fresh` (Info) when `changed && !stale`. On `mirror.fresh`, call `r.c.WakeLoops("mirror_fresh", <claiming loop names>)` so claims resume without waiting for each loop's interval (add a new `WakeMirrorFresh` constant next to the others in `approvals.go`).
   - Non-claiming loops (`mirror`, `approvals`, `costs`, ...) never see this gate, so the poller keeps running and can end the stale state.
   - The loop for `mirror` must not back off to a long wait while failing: check `nextWait`/`backoffAfter` still lets the poller retry within the interval (read `loop.go`); if backoff would delay recovery beyond one interval, exempt the mirror loop.
4. **`internal/controller/dispatch.go` (new): the wake dispatcher.**
   - `type Dispatcher struct { Wake func(reason string, names ...string); Item func(n int) (labels []string, isPR bool, ok bool) }`, with `func (d *Dispatcher) Handle(ev mirror.Event)`. If the architecture test (`internal/effects/archtest` or the repo-wide one) forbids `controller` importing `mirror`, put the dispatcher in `internal/servecmd/dispatch.go` instead, and keep only generic pieces in `controller`.
   - Mapping, using the existing wake reasons (`WakeApproval`, `WakeUnblocked`, `WakeUnblockedDeps`) and `owners(...)` from `approvals.go`:
     - `ard:approved` in `Added`, for an issue without a worker-stage label (the same filter `Tick` uses today): `Wake(WakeApproval, "triage")`.
     - `ard:needs-human` or `ard:executor:failed` in `Removed`: `Wake(WakeUnblocked, owners(item)...)` using the item's current labels from the mirror.
     - A `state` event with `State == closed` (or a `blocker` event): `Wake(WakeUnblockedDeps, ApprovalsName)` only when some open `ard:waiting` issue lists that number as a blocker (cheap scan of `Open()`); the approvals loop then releases and wakes triage.
     - A review `:done` label (parse with `labels.Parse`: role kind, `StageReview`, `StateDone`) in `Added`: `Wake(<reason>, "merger")` (add `WakeReviewDone`).
   - The debounce is the existing `Controller.WakeLoops` window (`DefaultFreedDebounce`, 2 s). Do not add another.
5. **`internal/controller/approvals.go`: replace the searches and the blocker sweep.**
   - Remove `Search`, `Blockers`, the `woken`, `blocked` and `started` bookkeeping, and the four `SearchIssues` calls.
   - New fields: `Waiting func() []WaitingItem` where `WaitingItem{Number int; Blockers []BlockerState}` and `BlockerState{Closed bool; Reason github.StateReason}`. servecmd builds it from `mir.Open()`: issues (not PRs) with `ard:waiting`, each edge resolved through `mir.Get(edge.Number)` for in-repo blockers (so a later close is seen without another call) and otherwise the edge's stored state; an unknown state counts as open.
   - `Release func(ctx, n) error` and `Wake` stay. `Paused` stays.
   - `Tick` runs the same decision as `releaseWaiting` today: any open blocker means nothing; any blocker closed as `not_planned` or `duplicate` means wake triage (the gate escalates); otherwise `Release`, then `Wake(WakeUnblockedDeps, "triage")`. Release behaviour is unchanged: `releaseWaiting` in `internal/servecmd` removes `ard:approved` and the engineer `:done`, requests a re-plan and posts one comment, and stays safe to retry. Do not change it.
   - Zero `GetBlockedBy`/`SearchIssues` calls in steady state. `Interval` stays `intervals.approvals`, now a pure in-memory backstop.
   - An empty or not-yet-loaded mirror (`!Loaded()`) means the tick does nothing.
6. **`internal/servecmd/serve.go`:** create the mirror (it exists: `mir := mirror.New(time.Now)`).
   - `mir.Subscribe(disp.Handle)` with `Wake: w.wakeLoops`.
   - Pass `Deps.Stale` from a `mirror.Staleness` created at start, using `cfg.Intervals.Mirror`.
   - Build the new `ApprovalWatch` (replacing the literal near `serve.go:855`) with `Waiting` and `Release` only; the `Search` and `Blockers` wiring goes away.
7. **Snapshot and UI.** Add `MirrorStale bool` to the snapshot (find where `MirrorInterval` and `OpenAsOf` are set in `internal/servecmd` and `internal/snapshot`). In `internal/ui/asof.go`, when `MirrorStale` is true show `claims paused` next to the stamp (red; it is already red past 3×) and in the dashboard health area. Keep the ASCII fallback (`glyph`) and the width cut rules. Strings are static, so no sanitising issue.
8. **`docs/proposal.md`:** update the `ard:waiting` row (line ~77: the approvals watch), the approvals-watch paragraph, "One pool of job slots" (~line 322: claims pause while the mirror is stale; a freed slot does not claim during a stale pause), the kill-switch list (~line 598: the stale pause is a fifth, automatic claim stop, separate from the four pause sources, which fails closed as they do, with `mirror.stale` and `mirror.fresh` logs, and note the mirror/approvals/costs loops keep running), and the mirror paragraph (~line 600: change events and the dispatcher; remove "change events come in a later part"). Also change `intervals: ... approvals: 1m` text to say it is a backstop. Check `internal/docscheck` still passes.

### Network inputs
None.

### Test plan
Command: `make lint test` (and `go test ./internal/mirror ./internal/controller ./internal/servecmd ./internal/effects ./internal/ui ./internal/snapshot`). No network.

- `internal/mirror/events_test.go`
  - `TestEventsLabelsAddedRemoved`: `Apply` an item with new labels, expect one event with the right `Added` and `Removed`.
  - `TestEventsWriteThroughThenPollNoDuplicate`: `AddLabels` emits one event, then an `Apply` with the same labels and a newer `updated_at` emits none.
  - `TestEventsStateClosed`: `SetState` closed with reason `completed` emits a `state` event.
  - `TestEventsNoneBeforeLoaded`, `TestEventsNoChange`, `TestSubscriberRunsOutsideLock` (subscriber calls `m.Get` without deadlock).
- `internal/mirror/stale_test.go` (fake clock): `TestStalenessThreshold` (89 s is fresh, 91 s is stale with a 30 s interval), `TestStalenessStartGrace`, `TestStalenessTransitionOnce`, and recovery after `MarkPoll`.
- `internal/controller/dispatch_test.go` with a fake `Wake` recorder:
  - `ard:approved` added wakes `triage`, and is ignored when a worker label is present or the item is a PR.
  - `ard:needs-human` removed on an item labelled `ard:pending` wakes `triage`. `ard:executor:failed` removed on a worker-stage item wakes `workers`.
  - A blocker closure with an open waiting dependent wakes `approvals`. With no dependent it wakes nothing.
  - A review `:done` label wakes `merger`.
- Wake timing through the real controller (extend `internal/controller/wake_test.go`): a human `ard:approved` applied to the mirror by a fake poll is seen by the triage loop within the debounce, with a fake clock if `Controller` has a clock hook (otherwise shrink `Deps.FreedDebounce`). This is the "human approval or retry seen by a poll wakes the right loop" case.
- `internal/controller/approvals_test.go`: rewrite the existing cases onto `Waiting`.
  - All blockers closed as completed: `Release` is called once and triage woken.
  - An open blocker: no release.
  - A blocker closed as `not_planned`: no release, triage woken.
  - A `Release` error is returned and the next tick retries.
  - `Paused` skips the tick.
  - A counting stub proves no search or blocker call happens (the fields no longer exist, so this holds at compile time; also assert zero calls on the `fake` reader in a servecmd-level test).
- `internal/servecmd`: `TestApprovalsReleaseFromMirror` drives a mirror with a waiting issue whose blocker closes through `mir.SetState`, and checks the release effects (`ard:approved` and the engineer `:done` removed, re-plan requested, one comment) using the fake effects, with zero `BlockedBy` calls on the fake reader after the initial load.
- `internal/controller/scheduler_test.go`: `TestStalePausesClaims`: with `Deps.Stale` returning stale, a `Claims() == true` loop does not tick and a `Claims() == false` loop does. Then fresh: `WakeMirrorFresh` ticks the claiming loop. Also check `mirror.stale` is logged exactly once over several ticks and `mirror.fresh` once on recovery. Edge: a stale gate must not change the pause state recorded by `recordPause`.
- `internal/ui`: `as of` render with `MirrorStale` (wide, narrow, ASCII, below 40 columns hidden).

### Risk
Medium.
- It changes when every claiming loop may run (merges, scanner filings and stale closes included). It fails closed, so a long GitHub outage stops work until a poll succeeds, which is intended.
- Concurrency: events are emitted by the mirror from the poller, the effect layer and tests; delivery must happen after the lock is released and subscribers must be non-blocking.
- The release path moves from live reads to mirror data. Blocker state for in-repo edges must be resolved from the mirror item, not the edge's stored state, or a late close is missed. The 30 min resync backstop re-reads waiting issues' blockers.
- Nothing under `.ard/` or `.github/` changes, and no secrets. `docs/proposal.md` is the design source of truth; check `merge.protected_paths` in `.ard/config.yaml` before the worker starts.

### Size
M to L (about 600 to 900 changed lines including tests and docs). Files: `internal/mirror/mirror.go`, `internal/mirror/events.go` (new), `internal/mirror/stale.go` (new) and tests; `internal/controller/approvals.go`, `dispatch.go` (new), `scheduler.go`, `controller.go` (Deps) and tests; `internal/servecmd/serve.go`, `mirror.go`, snapshot wiring and tests; `internal/snapshot`; `internal/ui/asof.go` and tests; `docs/proposal.md`.

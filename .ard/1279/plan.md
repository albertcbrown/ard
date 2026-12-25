# Plan for #1279

## Implementation

Choice: the mirror poller re-reads the blocked-by edges of every open `ard:waiting` issue on a slow timer (`WaitingEvery`, 5 minutes). It runs in the `mirror` loop's own `Poller.Poll`, which is off the triage tick, so the tick gains no GitHub call and the gate and `Mirror.SetBlockers` are unchanged. This is simpler than a gate-side live re-read, which would need per-issue state and a path from the gate into the mirror. The existing resync backstop (every 30 minutes) stays.

### Steps
1. `internal/mirror/poller.go` (edit): add the const `WaitingEvery = 5 * time.Minute` next to `ResyncEvery`. Add the field `lastWaiting time.Time` to `Poller`. Add the new method `func (p *Poller) refreshWaiting(ctx context.Context)`. It does nothing while `p.now().Sub(p.lastWaiting) < WaitingEvery`. Otherwise it sets `p.lastWaiting = p.now()`, loops over `p.M.Open()`, and for each non-PR item with `hasLabel(it.Labels, labels.Waiting)` calls the existing `p.readBlockers(ctx, it.Number)`. `readBlockers` logs failures and keeps the old edges, so one bad read does not stop the rest. Reason: removing a link does not change `updated_at`, so only a timer sees it.
2. `internal/mirror/poller.go`: in `Poll`, call `p.refreshWaiting(ctx)` after a successful `p.delta(ctx)`, which includes the 304 path. After a resync, set `p.lastWaiting = start` inside `resync`, because resync already re-reads every waiting issue. Keep the `p.mu` lock. A failed delta returns its error first and skips the refresh. `SetBlockers` already notes the change, so the mirror emits an event and the existing `unblocked-deps` wake (dispatcher in `internal/servecmd`) fires when the edges change. Check `internal/servecmd/dispatch.go` to confirm that a blocker-set change on a waiting issue wakes the approvals watch; make no change if it does.
3. `internal/mirror/poller.go`: update the doc comment on `Poller` to say that waiting issues' edges are refreshed every `WaitingEvery`.
4. `docs/proposal.md` (the mirror text at about line 617, "Blocked-by edges are read when an issue is new or its `updated_at` changed, and for every `ard:waiting` issue at each resync"): add "and for every open `ard:waiting` issue every 5 minutes (a removed link does not change `updated_at`), inside the mirror loop, never on the triage tick". Also edit the matching sentence in the Dependencies paragraph if it claims edges only change with `updated_at`. Check with `grep -rn "at each resync" docs/` and update `docs/site/*.md` where it repeats this. Run the docscheck tests (`internal/docscheck`).

### Network inputs
None.

### Test plan
Run `make lint test`. Add the tests to `internal/mirror/poller_test.go`, using the existing `stubReader` and `setup`:
- `TestWaitingEdgesRefreshedEvery5m`: issue 1 is open and labelled `ard:waiting` (`labels.Waiting`) with `blockers[1]` holding one open ref. The first Poll resyncs and loads the edge. Then set `blockers[1] = nil` with an unchanged `updated_at`, set `r.delta = NotModified`, and advance the clock 2m. Poll: the edge is still there and `blockCalls` is unchanged. Advance to 6m and Poll: `Get(1).BlockedBy` is empty and `BlockersKnown` is true.
- `TestWaitingRefreshSkipsOthers`: an unlabelled issue and a PR get no `BlockedBy` call.
- `TestWaitingRefreshErrorKeepsEdges`: a stub that returns an error on that read leaves the old edges and the Poll still succeeds. This needs a small `blockErr` map on `stubReader`.
- `TestWaitingRefreshAfterResyncNotRepeated`: a Poll within 5m after a resync makes no extra `BlockedBy` calls.
- An end-to-end case with the GitHub fake (`internal/github/fake/fake.go`: `SetBlockedBy`, `RemoveBlockedBy`) in `internal/servecmd/dispatch_test.go` or a new `internal/mirror` test with the fake as `Reader`. Remove the edge without bumping `updated_at` and Poll after 5m. The mirror edge disappears, and the gate's `start` verdict (existing helpers in `internal/servecmd/triage*_test.go`) is no longer `waiting`. Use the fake only if the `internal/mirror` architecture test allows the import; otherwise put the test in `servecmd`.
- The existing `TestResyncBlockers` and the `-race` tests must still pass.

### Risk
Low. The change is read-only and sits in one package. The cost is one extra `GET .../dependencies/blocked_by` per waiting issue every 5 minutes, which is small and paced by the poller. No protected paths, migrations or public interfaces change. The poller already holds a mutex for its calls, so the new reads add no concurrency.

### Size
S to M (about 60 to 150 changed lines with tests and docs). Files: `internal/mirror/poller.go`, `internal/mirror/poller_test.go`, `docs/proposal.md`, and possibly one test file in `internal/servecmd` plus `docs/site/*.md`.

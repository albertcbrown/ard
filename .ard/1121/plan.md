# Plan for #1121

## Implementation

### Steps

Decision: `merge.queue_depth` (default 1, at least 1) replaces `merge.max_updates_per_tick`. The old key stays accepted as a deprecated alias so existing configs still load: if only the old key is set it supplies the depth, if both are set `queue_depth` wins, and loading logs a deprecation warning. The repository's own `.ard/config.yaml` does not set it, so no protected file changes. Note that an alias value of 15 would keep today's behaviour for anyone who set it explicitly.

1. `internal/config/raw.go` (`rawMerge` decode, ~line 229): add a `queue_depth` case (`queueDepth *int`, same `decodeValue` pattern as `max_updates_per_tick`). Keep the `max_updates_per_tick` case and update the unknown-key message to list all three keys.
2. `internal/config/defaults.go` (~lines 26, 220, 358): add `defaultQueueDepth = 1` and exported `DefaultQueueDepth`. Resolve into new `Resolved.Merge.QueueDepth`: `queue_depth` if set, else the alias `max_updates_per_tick` if set, else 1. Keep the "at least 1" validation, with the key name of whichever was used in the error. Remove `DefaultMaxUpdatesPerTick` and the `MaxUpdatesPerTick` field (`internal/config/types.go` ~line 62) once nothing reads them; keep a `Deprecated` note in the resolved view when the alias was used.
3. `internal/config/keys.go` (line 18): add `merge.queue_depth` to the known keys. Update `keys_test.go` (line 41 lists keys).
4. `internal/config/render.go` (lines 37, 172): add `queue_depth` to the rendered merge block. Regenerate `internal/config/testdata/resolved.golden` (use the repo's update flag or edit by hand).
5. `internal/merger/loop.go`: replace `tick.updates` / `maxUpdates()` with `queueDepth()` reading `cfg.Merge.QueueDepth` (default `config.DefaultQueueDepth`). Replace `sortByPriority`'s number tie-break with a stable ready-time order:
   - New `Loop.readySince map[int]time.Time` (guarded by `l.mu`), set the first tick a PR passes all pre-merge gates (the point where `consider` would reach the checks or the update step) and dropped in `forget` when the PR is no longer a candidate or when the head leaves the queue (see 7). Order key: priority, then ready time, then PR number. PRs not yet ready sort after ready ones of the same priority, by number.
   - A PR that becomes ready with a better priority goes ahead of older lower-priority ones but never pre-empts the running head: keep a `Loop.head` set of PRs whose update was issued and whose CI is running, and sort those first within the first K slots.
6. `internal/merger/loop.go` `Tick` and `internal/merger/merge.go` `consider`: turn the loop into two passes.
   - Pass 1 (cheap, no side effects): run the gates up to and including "conflict" for each candidate to classify it `ready`, `blocked/leaves queue` (needs-human, conflict, red checks, closed, blocked labels, review not done) or `waiting`. Split `consider` into `evaluate` (gates a through g, returns a status) and `act` (behind-main update, checks, protected paths, merge) so the queue can order evaluation without side effects. Keep gate order and every existing log line.
   - Pass 2: build the queue from the ready PRs in order. For the first K (queue depth) entries only, run `act`: update if behind and wait for checks. A PR at position p > 0 may be updated and checked but must not call `t.merge` unless every PR ahead of it has merged this tick; in practice only position 0 is allowed to merge, so a tick still ends on a merge. For positions >= K skip with reason `queued` (new skip reason constant) and no `UpdateBranch`.
   - A head that leaves the queue (red checks, conflict round, needs-human, closed, protected path without approval) is simply not `ready` in pass 1, so the next PR becomes the head in the same tick. A PR that becomes ready again gets a fresh `readySince`, which puts it at the back of its priority level.
   - Dry-run: `act` already logs `merge.would_update` and `merge.would_merge`; since only queue positions < K run `act`, these appear for the head only (K=1).
7. `internal/merger/loop.go`: position logging. Keep `Loop.positions map[int]int` from the previous tick; when a PR's position or the head changes, log `t.log.Info("merge.queued", "pr", n, "position", pos, "head", headPR)`. Record the current queue in the outcome: add `Queue []QueueItem{Number, Position int}` to `controller.TickOutcome` (`internal/controller/outcome.go`) with `OutcomeRecorder.SetQueue(items)`, and copy it in `Outcome()`.
8. `internal/snapshot` (`idle.go`/`open.go`, the code that builds `IssueView` from `OutcomeSource.Outcomes()`): add `QueuePos int` (0 = not queued, 1 = head) to the issue and PR views from `Outcomes()["merger"].Queue`. `internal/ui/masterdetail.go` and `internal/ui/detail.go`: show "merge queue #N" (and "head") in the issue and PR detail pane and the list row. Treat the text as fixed strings; no issue text is rendered.
9. `internal/merger/doc.go`: rewrite the paragraph about "updates at most merge.max_updates_per_tick" and gate 4 to describe the serial queue, `merge.queue_depth` and `merge.queued`.
10. `docs/proposal.md` (line 423 merger section and config example at line 504) and `docs/site/configuration.md` (line 106 and a note on `docs/site/command-center.md` for the queue position): document the queue, `merge.queue_depth` (default 1) and the deprecated alias. Add the new keys and log event to any events list in the docs.

11. Head time limit (owner addition, `merge.head_timeout`): duration, default `30m`, minimum `5m`. Config, same pattern as `queue_depth`: `internal/config/raw.go` (`headTimeout *time.Duration`, decoded like other duration keys in the file), `defaults.go` (`defaultHeadTimeout = 30 * time.Minute`, exported `DefaultHeadTimeout`, error `must be at least 5m` naming `merge.head_timeout`), `types.go` (`Merge.HeadTimeout time.Duration`), `keys.go`, `render.go` (rendered as a duration string, as other durations are) and `testdata/resolved.golden`. Update the unknown-key message in `raw.go` to list it.
12. `internal/merger/loop.go`: add `Loop.headSince map[int]headClock{sha string; since time.Time}` (guarded by `l.mu`), cleaned in `forget`. Each tick, for each PR in positions < 1 (the head, not the whole depth K), set the clock when it first becomes head or when its head SHA changes (a new SHA, including after `updateBranch`, restarts it); never reset on an unchanged SHA. If required checks are still pending or missing and `now - since >= HeadTimeout`: drop the PR from the head (reset its `readySince` to now so it goes to the back of its priority level), log once `t.log.Warn("merge.head_timeout", "pr", n, "head", sha, "waited", d)`, and let the next PR become head in the same tick. Use the loop's existing clock (check for a `Deps` clock/`now`; add one if absent so tests do not sleep). Green checks before the limit merge normally; red checks still follow the existing failure path. A timed-out PR rejoins normally and merges when it is head again with green checks. Under queue_depth K>1 the timeout applies to position 0 only, since only the head blocks the queue.
13. `docs/proposal.md` (merger section and config example) and `docs/site/configuration.md`: document `merge.head_timeout` (default 30m, minimum 5m, what the clock measures, back-of-priority-level behaviour, the `merge.head_timeout` WARN event). Also update the `internal/merger/doc.go` text from step 9.

### Network inputs
None.

### Test plan

Command: `make lint test` (single package: `go test ./internal/merger ./internal/config ./internal/snapshot ./internal/ui ./internal/controller`). Merger tests use the existing fakes in `internal/merger/harness_test.go` and `loop_test.go`; no network.

- `TestQueueStrictOrder` (`internal/merger/loop_test.go`): ready PRs A<B<C, B's checks green first, A pending. Expected: nothing merges, only A is updated; B and C get no `UpdateBranch`. Once A is green, A merges; the next tick B becomes head.
- `TestQueueHeadFailsCI`: A's checks go red. Expected: A gets needs-human, B is the head in the same tick; when A is ready again it is behind C at the same priority.
- `TestQueueHeadConflict`: A conflicts, a conflict round is requested, B proceeds.
- `TestQueuePriorityP0`: a P0 PR becomes ready while A (normal) is running CI. Expected: A stays head until it merges or leaves; with no running CI the P0 PR is the head.
- `TestQueueDepthTwo`: `queue_depth: 2`, A, B, C. A and B are updated together, C is not, B green first does not merge, B merges after A.
- `TestQueueDryRun`: dry-run logs `merge.would_update` and `merge.would_merge` for the head only.
- `TestQueueLogsPosition`: `merge.queued` is logged on a position change and not repeated for unchanged positions.
- `TestQueueStableOrder`: the order does not change when another PR's CI finishes first; a PR keeps `readySince` across ticks.
- `TestHeadTimeoutMovesBack` (`loop_test.go`): head checks stay pending past `head_timeout` (fake clock advanced). Expected: head goes behind the other ready PR at its priority, the next PR gets `UpdateBranch`, one `merge.head_timeout` WARN logged, not repeated next tick.
- `TestHeadTimeoutResetsOnNewSHA`: head is updated (new SHA) just before the limit; clock restarts, no timeout.
- `TestHeadTimeoutGreenBeforeLimit`: checks turn green before the limit; head merges normally, no WARN.
- `internal/config/load_test.go`: `TestLoadHeadTimeout` (unset -> 30m, `5m` ok, `4m` and `0` rejected with the key name, wrong type error); update golden and `keys_test.go`.
- Update existing tests in `loop_test.go` that assert the 15-update cap (e.g. waiting_update) to the new behaviour; check `internal/merger/integration_test.go` still passes.
- `internal/config/load_test.go`: replace `TestLoadMaxUpdatesPerTick` with `TestLoadQueueDepth` (unset -> 1, null -> 1, 2, alias only -> alias value, both -> queue_depth wins, 0 and negative rejected with the key name, wrong type error). Update `keys_test.go` and the golden file.
- `internal/snapshot` and `internal/ui`: a PR with a queue position renders "merge queue #2" in the detail; position 0 renders nothing.
- Edge cases: empty queue, a single PR, K greater than the queue length, a PR that disappears mid-tick, `mergeable` unknown on the head (head waits, others do not merge).

### Risk

Medium. The merger is the gate for every merge, so a wrong order or an ungated merge is serious; the plan keeps every gate and fail-closed read as is and only changes which PRs may act. Public interfaces: the config schema (new key, deprecated alias) and `controller.TickOutcome`. No migration and no concurrency change beyond new fields guarded by `l.mu`. No `merge.protected_paths` file is touched. Throughput drops by design with K=1; a stuck head (CI that never finishes) would block the queue, so the head leaves on failure, needs-human, conflict or `merge.head_timeout` (new key, default 30m, min 5m).

### Size

L. Files: `internal/config/{raw,defaults,types,keys,render}.go`, `keys_test.go`, `load_test.go`, `testdata/resolved.golden`, `internal/merger/{loop,merge,candidates,doc}.go` and tests, `internal/controller/outcome.go`, `internal/snapshot/*`, `internal/ui/{masterdetail,detail}.go` and tests, `docs/proposal.md`, `docs/site/configuration.md`, `docs/site/command-center.md`.

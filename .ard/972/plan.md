# Plan for #972

## Implementation

### Steps
1. `internal/mirror/mirror.go`: make writes by the poller never revert newer data. In `upsert` (shared by `Apply` and `Replace`), skip the incoming issue when an item with that number exists and `!is.UpdatedAt.After(old.UpdatedAt)`; otherwise store it as now. `Replace` still keeps the number in `seen`, so a skipped item is not dropped. Reason: a write-through keeps the old `updated_at`, so a poll that returns the same or older data must not undo it; newer GitHub data wins. Check `mirror_test.go` and `poller_test.go` for cases that re-apply equal timestamps with changed fields, and update them to use a newer `updated_at`.
2. `internal/mirror/mirror.go`: add writer methods (all under `m.mu`, no-op when the item is absent, never touch `lastPoll`, `Counts` or `Loaded`):
   - `func (m *Mirror) AddLabels(n int, labels ...string)` — adds labels not already present.
   - `func (m *Mirror) RemoveLabel(n int, label string)`.
   - `func (m *Mirror) SetState(n int, state, reason string, ts time.Time)` — sets `State`, `StateReason` (cleared on reopen), `ClosedAt` (= ts on close, zero on reopen; use `m.now()` when ts is zero).
   - `func (m *Mirror) AddBlocker(n int, e Edge)` — appends unless the same `Repo`/`Number` edge exists, respecting `maxEdges`.
   - `func (m *Mirror) SetUpdatedAt(n int, t time.Time)` — only moves forward.
   Reason: the decorator needs a small mutation API; none exists (only `Apply`, `Replace`, `SetBlockers`).
3. `internal/effects/mirrored.go` (new): define the consumer-side interface `MirrorSink` with `AddLabels`, `RemoveLabel`, `SetState`, `AddBlocker`, `Get(n int) (mirror.Item, bool)` shaped so `*mirror.Mirror` satisfies it. To avoid an import cycle (check verified: `internal/mirror` depends only on github, config, labels and similar, not on effects; also check the architecture test under `internal/effects/archtest` and `docs/layout.md` allow effects to import mirror, and otherwise use the type-only interface variant), `effects` may import `mirror` directly, otherwise keep the interface type-only with plain parameters (`Edge` replaced by `AddBlocker(n, blocker int, state, reason string)`). Add:
   - `type Change struct { Number int; Kind string; Added, Removed []string; State, Reason string }` and `type ChangeHook func(Change)` — part 4's hook; the default is nil and nothing is emitted.
   - `type Mirrored struct { Effects; sink MirrorSink; hook ChangeHook }`, `func WithMirror(fx Effects, sink MirrorSink, hook ChangeHook) Effects`. `WithMirror` returns `fx` unchanged when `fx.DryRun()` is true or `sink` is nil, so dry-run can never touch the mirror.
   - Overrides, each calling the inner method first and returning its error with no mirror change on failure: `AddLabels`, `RemoveLabel`, `UpdateIssue` (only when `u.State != nil`; apply `SetState` with `u.StateReason`; title/body changes are out of scope), `UpdateIssueBody` (delegates to inner, no mirror change), `AddBlockedBy` (edge state taken from `sink.Get(blocker)` when present). The writer methods return no response, so `updated_at` is kept as is (the next delta poll reconciles); say so in a comment.
   - Embed `Effects` so every other method (`CreateIssue`, `MergePR`, git, etc.) passes through. Note `UpdateIssueBody` on the inner `Live` calls `Live.UpdateIssue` internally, so the override on the wrapper must not double-apply.
4. `internal/servecmd/serve.go`: `buildDeps` runs before the mirror exists, but `mir := mirror.New(time.Now)` (about line 313) sits right before `w := &wiring{... Effects: d.Effects ...}`. Change that literal to `Effects: effects.WithMirror(d.Effects, mir, nil)`; keep `d.Close` as is (it was taken from the inner value in `buildDeps`). Same mirror instance as the poller and UI. Dry-run needs no special case because `WithMirror` returns the dry-run effects unchanged. Check whether anything else reads `d.Effects` before `wiring` and should also be wrapped.
5. `docs/proposal.md`: in the "The issue mirror" paragraph of the Observability bullet (about line 600) add a short "write-through" description: a decorator on `effects.Live` applies each accepted label add/remove, state change and `AddBlockedBy` to the mirror at once; updated_at is kept because the writes return none; a poll with the same or older `updated_at` never reverts it, newer wins; dry-run never touches the mirror; change events are emitted by a hook in part 4. Also update `internal/mirror` line in `docs/layout.md` only if needed. Run the docs checker tests (`internal/docscheck`) since the repo checks docs.

### Network inputs
None.

### Test plan
Command: `make lint test` (`go vet`, `gofmt -l`, `go test ./...`); also `go test -race ./internal/mirror ./internal/effects`.
- `internal/mirror/mirror_test.go`:
  - `TestAddRemoveLabels`: add duplicate and new, remove present and absent; absent item is a no-op.
  - `TestSetState`: close with reason `completed`, reopen clears reason and `ClosedAt`.
  - `TestAddBlockerDedupes`.
  - `TestApplyIgnoresOlderOrEqual`: write-through then `Apply` with same `updated_at` and old labels keeps the write; `Apply` with a newer `updated_at` replaces it; `Replace` with the same/older data keeps the item and does not drop it.
- `internal/effects/mirrored_test.go` (new), using a fake writer like the recorder in `effects_test.go` and a real `mirror.Mirror`:
  - success cases for `AddLabels`, `RemoveLabel`, `UpdateIssue` close and reopen, `AddBlockedBy`: the mirror shows the change.
  - failure: inner returns an error, mirror is unchanged and the error is returned.
  - dry-run: `WithMirror(NewDryRun(...), m, nil)` returns the dry-run value itself; after calling effects the mirror is unchanged.
  - title/body-only `UpdateIssue` does not change state.
  - hook: a non-nil hook receives one `Change` per success and none on failure.
  - poll ordering through a `mirror.Poller` with a fake reader: after a write-through, a poll returning the same or older data keeps it; a poll returning a newer `updated_at` wins.
- Snapshot: in `internal/servecmd` (find the existing snapshot/mirror test), a test that after a write-through the snapshot built from the mirror shows the new label/state.
- Edge cases: synthetic/zero number still rejected by `Live` with no mirror change; item absent from the mirror.

### Risk
Low to medium. It touches no protected paths and no public CLI interface. The upsert change in step 1 affects every poll and resync, so the existing poller tests must stay green. Concurrency is covered by the mirror's mutex; the decorator holds no state. No migrations or security-sensitive code; labels and text stay data.

### Size
S to M (about 250 changed lines including tests and docs). Files: `internal/mirror/mirror.go`, `internal/mirror/mirror_test.go`, `internal/mirror/poller_test.go` (maybe), `internal/effects/mirrored.go` (new), `internal/effects/mirrored_test.go` (new), `internal/servecmd/serve.go`, a servecmd test, `docs/proposal.md`.

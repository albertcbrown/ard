# Plan for #1269

## Implementation

### Steps
1. `internal/deps/deps.go`: in `Ignored`, return true for any path with the prefix `docs/site/` (next to the existing `.ard/` prefix check). Fixed, not configurable: a config key would add a key, docs and golden files, and the issue allows the default. Reason: prose pages, a conflict round is cheap.
2. `internal/github/client.go`: add `DeleteBlockedBy(ctx context.Context, n, blocker int) error` to `Writer` (new; nil when the link is absent). The name avoids a clash with the fake's existing test helper `(*Fake).RemoveBlockedBy(n, blocker)`, which has a different signature and is used in `internal/deps/deps_test.go`.
3. `internal/github/http.go`: implement `(*HTTP).DeleteBlockedBy` (new): look up the blocker id with `GetIssue`, then `DELETE repos/{o}/{r}/issues/{n}/dependencies/blocked_by/{issue_id}`; treat 404 as nil; wrap errors with `h.fail` as `AddBlockedBy` does. Test next to `internal/github/blockedby_add_test.go` (new file `blockedby_delete_test.go`).
4. `internal/github/fake/fake.go`: implement `(*Fake).DeleteBlockedBy` (new) with `f.begin`, removing the entry from `f.s.blocked[n]`; a missing link is a no-op, an unknown issue wraps `github.ErrNotFound`.
5. `internal/effects/live.go`, `dryrun.go`, `mirrored.go`: add `DeleteBlockedBy`, mirroring `AddBlockedBy` (Live: `bad` checks and `l.done`; DryRun: `emit "DeleteBlockedBy"`; Mirrored: call inner, then drop the edge in the mirror sink and `emit(Change{Number: n, Kind: "blocker"})`). If the mirror sink has no remove-blocker method, add `RemoveBlocker(n, blocker int)` to `internal/mirror` (new) beside `AddBlocker`. Update the recorder and fail clients in `internal/effects/effects_test.go` and `mirrored_test.go` and any other `Writer` stub that stops compiling (`go vet ./...` finds them).
6. `internal/deps/apply.go`: extend the `Effects` interface with `DeleteBlockedBy`. Add `Reorient(ctx, fx, st, blockers BlockersOf, in ReorientInput)` (new) and a pure core `PlanReorient(approved int, stages map[int]int, rows []state.Dep, current map[int][]int) []Move` in `deps.go` (new). `Move` is `{Issue, Blocker int; Kind, Why string; Drop bool}` (Drop true when no swap).
   - Candidates are `issue_deps` rows with `State == DepAdded` and `Kind` of `overlap` or `migration` where the approved issue is `Issue` and the live list still has `Blocker`. Rows of kind `prerequisite` or `naming`, and links not in `issue_deps` (human-added), are never touched. This is how ard-set is told from human-added.
   - A move happens only when the approved issue's `Stage` is `StageApproved` or higher and the blocker's stage is `StageOther` (not approved, in work or in review).
   - The swap makes the old blocker blocked by the approved issue. Use `WouldCycle` on the new direction (after the old link is deleted); if it would cycle, or the old blocker is at `closeout.MaxBlockedBy`, or the pair is in `Removed`, just drop it.
   - Apply: `DeleteBlockedBy`, `MarkDepRemoved` (old direction), then `AddBlockedBy` plus `RecordDepAdded` for a swap. Skip state and comments when `fx.DryRun()`. Post one updated comment per touched issue through the existing `comment` helper. Extend `CommentBody` with a "ard removed the link to #N (reason)" line so the body changes and a new comment goes out. Hold the package `mu`.
7. `internal/deps/runner.go`: add `(*Runner).Reorient(ctx, approved int)` (new). It lists open issues for stages (`stageOf`), reads live blockers via `BlockedBy`, calls `Sync`, then `PlanReorient` and `Apply`-style execution. Failures are logged, never returned (same rule as `Run`).
8. Call site: the approvals watch in `internal/controller/approvals.go` is mirror-only with no GitHub calls, so do not put the write there. The dispatcher (`internal/servecmd/dispatch.go`) already wakes triage with `WakeApproval` when `ard:approved` is added. In `internal/triage/fanin.go`, at the point the gate sees an approved issue before `decideFanIn`, call a new optional `Deps.Reorient func(ctx context.Context, n int)` (new field in `triage.Deps`, nil-safe), once per issue per approval. Wire it in `internal/servecmd/triage.go`/`reaping.go` from the `depslink.Runner` built near `reaping.go:346`. This differs from the issue's wording ("approvals watch") and is flagged in Open issues.
9. Optional item 3: in `internal/triage/fanin.go`, in the `fWait` branch with an approved issue, if every in-repo blocker (from `t.blockersOf`) is open and without `ard:approved`, in-work or in-review labels, log `triage.gate_wait` with `reason=blocked_by_unapproved`. Keep it log-only; skip if it needs more than about 30 lines.
10. `docs/proposal.md`: update the "Suggested dependencies (#757)" paragraph: `docs/site/` is ignored like docs/proposal.md; on `ard:approved` ard reverses or drops `overlap`/`migration` links it set when the blocker is not approved, in work or in review (never `prerequisite`, `naming` or human links), with one updated comment. Check `docs/site/` for a page that repeats this and keep `internal/docscheck` passing.

### Network inputs
None.

### Test plan
Run `make lint test`. Table-driven, GitHub fake, no network.
- `internal/deps/deps_test.go` `TestIgnored`: `docs/site/command-center.md`, `docs/site/roles/x.md` ignored; `docs/sitemap.md` and `internal/docs/site/x` not.
- `TestPlan`: two plans sharing only `docs/site/operations.md` give no edge; a shared Go file plus a docs/site file gives one edge naming the Go file.
- `TestPlanReorient` (pure): (a) approved #2 blocked by unapproved #1, kind overlap, ard-set: swap; (b) same with migration: swap; (c) blocker approved, in work or in review: no move; (d) kind prerequisite or naming: no move; (e) link absent from `issue_deps` (human-added): no move; (f) swap would cycle: drop; (g) row state removed: no move; (h) old blocker already at 5 blockers: drop.
- `TestReorientApply` with the fake and a real `*state.Store`: live links after the call, `issue_deps` states, exactly one new comment on the approved issue and one on the old blocker when swapped; re-running posts nothing (idempotent); dry-run changes nothing and records nothing.
- Failure: `DeleteBlockedBy` error leaves state unrecorded and does not panic.
- Fake, http and effects tests for `DeleteBlockedBy` (missing link no-op, unknown issue is `ErrNotFound`, dry-run emits op).
- `internal/triage/fanin_test.go`: the gate calls `Reorient` once for an approved issue and not for an unapproved one; the `blocked_by_unapproved` log line.

### Risk
Medium. New method on the public `github.Writer` interface, so every implementation and stub must be updated; it deletes GitHub links, so the ard-set-only guard (`issue_deps` kind and state) is the key safety rule. No migration, no protected paths (`.github/` is the only protected path and is untouched). Concurrency: reuse the `deps` package mutex; the triage tick and close-out can run together.

### Size
L (about 400 to 600 changed lines with tests). Files: `internal/deps/{deps.go,apply.go,runner.go,deps_test.go}`, `internal/github/{client.go,http.go,blockedby_delete_test.go}`, `internal/github/fake/fake.go`, `internal/effects/{live.go,dryrun.go,mirrored.go,effects_test.go,mirrored_test.go}`, `internal/mirror` (sink remove-blocker), `internal/triage/{fanin.go,loop.go,fanin_test.go}`, `internal/servecmd/{triage.go,reaping.go}`, `docs/proposal.md`.

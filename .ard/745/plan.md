# Plan for #745

## Implementation

### Steps
1. `internal/config/types.go`, `defaults.go`, `render.go`: add `Intervals.Issues Duration` next to `Approvals`. In `defaults.go` add `defaultIntervalIssues = Duration(5 * time.Minute)`, set it in `newResolved` (near line 80), resolve it with `intervalOr(raw.intervals.issues, ...)` (near line 161, adding the raw field and its YAML key `issues` in the raw intervals struct), and add `{"intervals.issues", res.Intervals.Issues}` to the minimum-check table (near line 172) so it enforces `minLoopInterval` (1m). Mirror `Approvals` in `render.go` (struct field at line 53, copy at line 159) so `ard config check` and the config screen (`c`) show it. Check any golden file or schema doc that lists the intervals.
2. `internal/snapshot/issues.go`: add `Replace(now time.Time, open []CachedIssue)` (new), which swaps the whole open set (removing numbers missing from the result), applies the same title and body cuts and the IssueCacheCap, and sets `asOf = now`. Add a bounded closed set: `ReplaceClosed(now, closed []CachedIssue)` (new, cap `IssueCacheCap`, newest numbers kept) and `Closed(now) []CachedIssue` (new). Keep `Add` and `Remove` unchanged for the searches. Reason: the loop is the owner of the list, while the searches stay a fast supplement.
3. New `internal/servecmd/issues.go`: `issuesLoop` with `Name() == "issues"` (const `issuesName`), `Claims() == false`, and `Interval(cfg)` returning `cfg.Intervals.Issues`. `Tick` calls `Reader.ListIssues(ctx, ListIssuesOpts{State: StateOpen})`. On error it returns a wrapped error and leaves the cache untouched. It skips `IsPR`, keeps only `ard:` labels (reuse the label filter from `cachingReader.SearchIssues`; factor it into a small helper in `snapshot.go`), then calls `Replace`. It then calls `ListIssues` with `State: StateAll, Since: now-7d`, keeps the closed non-PR issues and calls `ReplaceClosed`. The 7-day window is a const `closedWindow`, flagged for owner confirmation. The loop uses the unwrapped `w.Reader`, not the effect layer, so `--dry-run` behaves the same. The loop does not check the kill switch. Report counts (open, added, removed) through a small `slog` line, and expose them through `Controller` tick info if the tick has a result field. Otherwise the UI toast shows the open count from the snapshot (step 5).
4. `internal/servecmd/serve.go`: add `issuesLoop(w)` to `registerLoops` (after `digestLoop`; update the comment) and add `"issues"` to `knownLoops` so `runNowFn` and `--loops` accept it. Check how `runNowFn` is given its `loops` list (`serve.go`) and make sure it includes `issues`. Update the count and order in `internal/servecmd/rebuild_test.go:196` (16 loops, `issues` last, `Claims()` false).
5. `internal/snapshot/snapshot.go` (Taker): expose the open count and the closed set as needed (`Snapshot.Issues` already comes from the cache; add `ClosedIssues` only if #744 does not already carry it. Prefer to leave it out and just keep the cache API ready). Set the cache `asOf` as the last successful `issues` tick.
6. `internal/ui/keys.go`, `model.go`: in `handleKey`, after the `r`/`ctrl+l` check, handle `R` on view 1 and view 2 (view 1 included as the default; flagged for owner). If `m.runNow == nil`, do nothing. If `m.issueRefresh` (new field, `struct{ At time.Time; Open int }`) is pending, toast `already refreshing (started Ns ago)` and send no wake. Otherwise record `At = m.clock()`, toast `refreshing issues from GitHub…` and return `m.runNowCmd("loop", "issues")`. In the snapshot update path (where `Ticks` is consumed), find the `issues` `TickView`: when `End` is after `At` and `Err == ""`, clear the pending state and toast `issues refreshed: N open (+a −r)` (N from `len(snap.Issues)`, and the diff from the previous snapshot's numbers). When `Err != ""`, toast `issue refresh failed: <Clean(err)>`. Add a timeout of 2 minutes to the pending state so a lost tick cannot lock the key.
7. `internal/ui/help.go` (and the footer from #743 if it has landed on main; if it has not, add `R` to the help only and leave a TODO-free note in the PR): add "`R` reload issues from GitHub; `r` only redraws". Update the affected `internal/ui/testdata/*.golden` files (regenerate with the repository's golden update flag, as in `CLAUDE.md`).
8. `docs/proposal.md`: add `issues` to the loop list and to the kill-switch exceptions (around line 568, beside `costs`), add `intervals.issues` to the configuration section, add `R` to the view-2 bullet, and fix the "open-issues cache" wording around line 569 and in the snapshot text so it no longer says the cache is filled only from the loops' searches. Also update any docs/site config reference that lists the intervals.

### Network inputs
None.

### Test plan
Command: `make lint test`. No network; the GitHub fake Reader only.
- `internal/servecmd/issues_test.go`:
  - `TestIssuesLoopReplacesOpenSet`: first tick lists #1,#2,#3; second lists #1,#3. Expect #2 to leave the cache.
  - `TestIssuesLoopClosedWindow`: the fake records `Since`, which must be about now-7d. The closed set drops PRs and is capped at 200.
  - `TestIssuesLoopListErrorKeepsCache`: the fake returns an error. Tick returns it and the old cache is intact.
  - `TestIssuesLoopClaimsFalseAndInterval`: `Claims()` is false, and `Interval` returns the config value.
  - `TestIssuesLoopIgnoresPausedAndDryRun`: it still lists when paused, and calls no write method on the effects fake.
- `internal/servecmd/runnow_test.go`: `runNowFn` accepts `"issues"` and `wake` gets `("manual", "issues")`; an unknown loop still errors.
- `internal/snapshot/issues_test.go`: `Replace` removes missing numbers, applies the cap and sets `asOf`; `ReplaceClosed` is bounded.
- `internal/ui` table test: `R` calls the run-now stub once; a second `R` before `End` advances shows `already refreshing` and makes no call; a snapshot with `End` after the press shows the done toast with counts; a tick with `Err` shows the failure toast; `r` still only redraws; `R` with a nil `runNow` does nothing; the pending timeout frees the key.
- `internal/config` tests: the default is 5m, 59s is rejected, `1m` is accepted and `bogus` is rejected for `intervals.issues`.
- `internal/servecmd/rebuild_test.go`: the loop count and order.

### Risk
Low. It is a read-only loop and a new UI key. Touches no protected path (the edits to `.ard/config.yaml` are not needed; config defaults live in `internal/config`). Public surface: a new config key `intervals.issues` and a new loop name. Concurrency: the cache already has a mutex; `Replace` must hold it for the whole swap. API cost: ⌈open/100⌉ core calls per tick, small against the rate limit. Cap of 200 means a repository with more than 200 open issues shows only the highest 200 numbers (as today).

### Size
L (about 700 changed lines including tests, goldens and docs). Files: `internal/config/{types,defaults,render}.go` and tests, `internal/snapshot/{issues,snapshot}.go` and tests, `internal/servecmd/{issues.go (new),serve.go,runnow_test.go,rebuild_test.go}`, `internal/ui/{keys,model,help}.go`, the UI tests and goldens, `docs/proposal.md`.

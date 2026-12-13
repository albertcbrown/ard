# Plan for #793

## Implementation

### Steps
1. `internal/snapshot/issues.go`: add to `CachedIssue` the new fields `ClosedAt time.Time` and `StateReason string` (new; set for closed issues only). Keep `prepare` unchanged (value copy). Reason: the cache stores neither today.
2. `internal/servecmd/snapshot.go` `cachedIssue(h github.Issue)`: fill `ClosedAt` from `h.ClosedAt` (nil -> zero) and `StateReason` from `string(h.StateReason)`. The `issues` loop (`internal/servecmd/issues.go`) already lists closed issues for 7 days, so no loop change. No GitHub call is added anywhere.
3. `internal/state/jobs.go`: add `func (s *Store) IssueJobStats(ctx, issue int) (IssueJobStats, error)` (new) with `type IssueJobStats struct { FirstAt time.Time; ByStage map[string]int; Total int; PR int }`. One query on `jobs` where `issue = ? AND stage != 'scanner'`: min(created_at), count by stage, and the PR of the newest job with `pr > 0`. The merged PR is that job PR, so the UI needs no GitHub call; `PR = 0` means closed without a PR. Add a state test.
4. `internal/snapshot/snapshot.go`: add `ClosedAt, FirstJobAt time.Time`, `MergedPR int`, `StageJobs map[string]int` to `FinishedView`, keeping `Jobs` and `CostUSD`. Rewrite `finishedViews` (and its call at about line 494, dropping the `EndedSince`/`running` inputs if unused) to build from `t.cache.Closed()` (check the Taker's field for the IssueCache, else add one): keep entries with `StateReason == "completed"`, `ClosedAt` within `(now-DoneWindow, now]`, and ard involvement (an `ard:` label in `Labels` or `IssueJobStats.Total > 0`). Cost comes from `t.issueCost(ctx, n, key, true, fail)` (this is `IssueUsage`, all jobs and stages, `PeriodTotal`). Build the cost cache key from `Total` and `FirstAt` so it does not collide with the open-issue key (use a "closed:" prefix). Sort by `ClosedAt` descending, then issue number. Open issues never appear; `State` is no longer needed (remove it or set "done").
5. `internal/ui/stages.go` (loop at lines 344-352): for each `s.Finished`, build `stageCard{Issue, PR: x.MergedPR (0 shows "-"), Mark '+', State "done", Worker "" (none), Cost: x.CostUSD, Title}`. Use the existing PR-cell code from #791, but a Done card with PR 0 still shows `-` in a PR column that is on for the Done column. `Why` = `took 3h 12m · closed 2h ago · $4.12 · 9 jobs: 2 triage, 3 worker, 4 review · PR#761`. "took" is `ClosedAt - FirstJobAt` through the shared formatter `remaining`/`durText` in `internal/ui/eta.go` or `view.go` (pick the one #738 designates; reuse, do not add one); omit "took" when `FirstJobAt` is zero. Stage order for the breakdown: intake/triage, worker, review, merge, then others alphabetically; stage names as stored in `jobs.stage`. Titles come from the closed cache (add `ClosedTitles` or carry `Title` in `FinishedView`, since `s.Open` has no closed issues). `o` opens the PR when the card has a PR (existing behaviour of the PR slot).
6. Issue detail page (`internal/ui/detail.go`/`jobpage.go`, from #741): when the issue is in `s.Finished`, add a "Finished" block: took, closed ago, total cost, job breakdown, PR (linked with the existing link helper).
7. `docs/proposal.md` line 576 (view 2 paragraph) and the Done column wording: replace "Done lists work that finished in the last 24 hours ... each card shows how long ago it finished" with the new definition (issues closed as completed in the rolling 24h, `#n  PR#p  done  cost`, the `why` fields, newest closed first). Also note in the `issues` loop paragraph (line 581) that the closed set keeps the close time and reason.
8. Tests and goldens (below); regenerate with `go test ./internal/ui -run Stages -update`.

### Network inputs
None.

### Test plan
Command: `make lint test` (or `go test ./internal/snapshot ./internal/ui ./internal/state ./internal/servecmd`). No network.
- `internal/snapshot/snapshot_test.go`, table `TestFinishedViews`: closed completed in window is included; closed not_planned and duplicate excluded; open issue whose latest job is done excluded; closed 23h59m included, 24h01m excluded (boundary); closed completed with no `ard:` label and no jobs excluded; with no PR gives `MergedPR 0`; the newest PR wins when jobs have different PRs; order newest closed first.
- Cost totals: an issue with triage, worker, review and fix jobs sums all in `CostUSD`; none priced gives nil.
- Stage counts: `StageJobs` and `Jobs` match; `FirstJobAt` is the earliest job.
- `internal/state` test for `IssueJobStats` (scanner jobs ignored, empty issue gives zero).
- `internal/servecmd/issues_test.go`: the cache keeps `ClosedAt` and `StateReason`.
- `internal/snapshot/issues_test.go`: `ReplaceClosed` retains the new fields.
- `internal/ui/stages_test.go`: update `TestDoneColumnRolling24h` and the fixture at line 49; card row `#n PR#p done $x`, `-` for no PR, why text with `took 3h 12m`, `closed 2h ago`, breakdown `9 jobs: 2 triage, 3 worker, 4 review`; duration formatting cases (under 1m, 59m, 3h 12m, 1d 3h); missing `FirstJobAt` omits "took".
- Goldens `stages-*` regenerated and reviewed; a detail-page test for the Finished block.

### Risk
Medium. It changes the snapshot struct (`FinishedView`) used by the UI and the issues cache shape, but no migration, no protected paths (`.github/`, `.ard/config.yaml`, scanners/triage/workers/reviewers are untouched), no security-sensitive code and no new concurrency beyond the existing cache mutex. The titles are untrusted and must go through the existing `Clean` path. Known limit: queue time (`ard:pending`) is not recorded, so "took" starts at the first job creation. The merged PR is taken from job records, not from GitHub.

### Size
L. Files: `internal/snapshot/issues.go`, `snapshot.go`, `internal/servecmd/snapshot.go`, `internal/state/jobs.go`, `internal/ui/stages.go`, `internal/ui/detail.go` (or the detail page file), `docs/proposal.md`, the tests, and the `stages-*` goldens (the goldens make the diff large).

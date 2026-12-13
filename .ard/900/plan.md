# Plan for #900

## Implementation

### Steps

1. `internal/state/jobs.go`: add `func (s *Store) IssueJobs(ctx context.Context, issue int) ([]Job, error)`. Query `SELECT `+jobCols+` FROM jobs WHERE issue = ? ORDER BY created_at ASC, id ASC` (no LIMIT; the `jobs_issue` index exists), return through `collectJobs(rows, "issue")`. Return nil for `issue <= 0`. Reason: `RecentJobs(500)` loses old jobs.
2. `internal/ui/jobpage.go`: add `type IssueJob struct { JobID, Stage, Role, Status string; Attempt int; Start, End time.Time; Duration time.Duration; CostUSD *float64; PR int }` (new) and extend `JobSource` with `IssueJobs(ctx context.Context, issue int) ([]IssueJob, error)`. Add a `tea.Cmd` helper `loadIssueJobs(src JobSource, issue int)` and a `issueJobsLoadedMsg{issue int; jobs []IssueJob; err error}` (new), and store the result on `Model` (new field `detailJobs`). Start the Cmd where the detail page opens (the `enter`/open path that sets `m.detailIssue`), never from the snapshot-tick handler; ignore a message whose issue is no longer `m.detailIssue`. No rendering change: nothing reads `detailJobs` yet (part B does). Duration is `End-Start` for ended jobs and zero while running (UI computes live later).
3. `internal/servecmd/jobinfo.go`: extend `jobStore` with `IssueJobs(ctx, issue int) ([]state.Job, error)`; add `func (s *jobInfoSource) IssueJobs(ctx, issue int) ([]ui.IssueJob, error)` mapping `state.Job` (cost from `CostUSD`, falling back to `store.JobUsage` like `Job` does only if cheap; otherwise leave nil and show `—` later; prefer `CostUSD` only to avoid N queries). Update fakes that implement `jobStore`: `servecmd/agentlog_test.go` `fakeJobs`, `servecmd/scannerinfo_test.go` `fakeScannerStore` if they satisfy `jobStore`, and `ui/jobpage_test.go` `fakeJobs` (add the method).
4. `internal/snapshot/issues.go`: add `Author string` and `PR int` to `CachedIssue` (`prepare` keeps them; cut `Author` to a sane length, e.g. 100 runes). Author is untrusted text; the UI cleans it.
5. `internal/servecmd/snapshot.go` `cachedIssue`: set `Author: h.Author`. `servecmd/issues.go` needs no extra GitHub call: `ListIssues` already carries the author, so no new per-tick calls.
6. `internal/snapshot/open.go`: add `Author string` and `PR int` to `OpenIssue`. In `deriveOpen`, set `Author: c.Author` and `PR` from the newest job of the issue with `PR > 0` (add `PR int` to `TimelineEntry` in `snapshot/blocking.go`, filled by `Timeline`, and take the latest non-zero one; also use it as the fallback when `c.PR` is 0).
7. Closed facts: add `type ClosedIssue struct { Number int; Title, Body string; Labels []string; Author, StateReason string; ClosedAt time.Time; PR int }` (new, `internal/snapshot/issuelist.go` or `snapshot.go`) and `Snapshot.ClosedIssues []ClosedIssue` filled from `t.s.Issues.Closed()` in `Taker` (near `fillIssueList`, reading `Issues.Closed()` once, PR from the issue's jobs in `recent` or the done-list helper). Add `ClosedWindow` data: `Snapshot.ClosedWindow time.Duration` (7 days) and `ClosedCap int` (`IssueCacheCap`); export a constant `ClosedWindow` in `snapshot` and have `servecmd/issues.go` `closedWindow` use it so they cannot drift. Add `func (s Snapshot) ClosedIssue(n int) (ClosedIssue, bool)` and `func (s Snapshot) OutsideWindow(n int) bool` (true when `n` is in neither `Open` nor `ClosedIssues`). Reason: the UI shows jobs and totals plus a note when a closed issue is outside the cache window.
8. Closed PR: `IssueCache.ReplaceClosed` keeps `Author`/`PR` through `prepare` (no code change beyond step 4). Confirm `ReplaceClosed` does not drop `Author`.
9. Run `make fmt lint test`.

### Network inputs
None.

### Test plan
Test command: `make test` (or `go test ./internal/state/... ./internal/snapshot/... ./internal/servecmd/... ./internal/ui/...`). No network.
- `internal/state/recentjobs_test.go` (or new `issuejobs_test.go`): `TestIssueJobsMany` (600 jobs across 2 issues; all 520 of one issue come back, none of the other; oldest first, not capped); `TestIssueJobsRetries` (retry with `RetryOf`, attempts 1..3 in order, same-second `created_at` ordered by id); `TestIssueJobsRunning` (running job has zero `EndedAt`); `TestIssueJobsClosedIssue` (jobs of an issue number with no open cache entry still return); `TestIssueJobsNone` (unknown issue and `issue 0` give an empty result, nil error); cancelled context errors.
- `internal/servecmd/jobinfo_test.go`: `TestIssueJobsMapping` (duration `End-Start`, zero while running, PR, cost nil/non-nil).
- `internal/ui/jobpage_test.go`: opening the detail page issues exactly one `IssueJobs` call; a snapshot tick makes none; a stale message for another issue is ignored; an error is held without a panic.
- `internal/snapshot/open_test.go`: `TestOpenIssueAuthorAndPR` (cached author appears; PR from the newest job with a PR; none gives 0).
- `internal/snapshot/issues_test.go`: author and PR kept by `Add`, `Replace`, `ReplaceClosed`.
- `internal/snapshot/snapshot_test.go`: closed issue in the cache appears in `ClosedIssues` with title, body, labels, state reason, closed at, author and PR; an issue in neither set gives `OutsideWindow == true`; an open issue gives false.
- `internal/servecmd/issues_test.go` with `github/fake`: seed an open issue and a closed issue with `Author`, run `issuesTicker.Tick`, assert cache author; assert the fake saw the same two `ListIssues` calls as before (no new calls).
- Existing goldens must not change (no UI change).

### Risk
Low. Read-only data paths. Public interface `ui.JobSource` gains a method, so every implementer and fake must be updated (compile-time checked). No migrations (existing `jobs_issue` index). Author text is untrusted but only stored raw, as other cached text is. No protected paths touched. Open: confirm that `.ard/config.yaml` `merge.protected_paths` does not cover `internal/ui` or `internal/state`.

### Size
M (roughly 200-300 changed lines with tests). Files: internal/state/jobs.go, internal/state/issuejobs_test.go (new), internal/ui/jobpage.go, internal/ui/model.go, internal/ui/jobpage_test.go, internal/servecmd/jobinfo.go, internal/servecmd/jobinfo_test.go, internal/servecmd/agentlog_test.go, internal/servecmd/snapshot.go, internal/servecmd/issues.go, internal/servecmd/issues_test.go, internal/snapshot/issues.go, internal/snapshot/open.go, internal/snapshot/blocking.go, internal/snapshot/issuelist.go, internal/snapshot/snapshot.go and their tests.

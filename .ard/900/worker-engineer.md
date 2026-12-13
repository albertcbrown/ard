---
role: engineer
status: done
attempt: 1
---
Adds the controller-side data for the issue detail page (part A): an uncapped per-issue job query served through the job source and loaded when the detail opens, the author and PR on cached and open issues, and closed-issue facts with an out-of-window check. No layout change.

## Changes
- `state.Store.IssueJobs(issue)`: all jobs of one issue, oldest first, no limit; nil for issue <= 0.
- `ui.JobSource` gains `IssueJobs`; new `ui.IssueJob`, `issueJobsLoadedMsg`. `Update` starts a `tea.Cmd` after a key press when the detail is open for an issue not yet loaded (so never on a snapshot tick); a stale message for another issue is ignored; an error is held in `detailJobsErr`. Closing the detail clears it. Nothing renders `detailJobs` yet.
- `servecmd/jobinfo.go`: `jobStore` gains `IssueJobs`; `jobInfoSource.IssueJobs` maps jobs (duration End-Start, zero while running, cost from the job record only).
- `snapshot`: `CachedIssue.Author` (cut to 100 runes) and `PR`; `OpenIssue.Author` and `PR` (newest job with a PR, else the cached PR); `TimelineEntry.PR`; `ClosedIssue`, `Snapshot.ClosedIssues`, `ClosedWindow`, `ClosedCap`, `Snapshot.ClosedIssue(n)`, `Snapshot.OutsideWindow(n)`; exported `snapshot.ClosedWindow`, which `servecmd/issues.go` now uses. The closed PR reuses the `IssueJobStats` call already made per issue, so there are no new queries or GitHub calls.
- `servecmd/snapshot.go`: `cachedIssue` copies the author.

## Testing
`go vet ./...`, `gofmt -l` and `go test ./...` all pass. New tests: state (`issuejobs_test.go`: 520 jobs uncapped, retries and same-second order, running job, none/zero/cancelled); servecmd (`TestIssueJobsMapping`, issues tick keeps author and makes the same two ListIssues calls); snapshot (author and PR in open issues, closed facts and `OutsideWindow`, cache keeps author/PR through Add/Replace/ReplaceClosed); ui (one load on open, none on a tick, stale message ignored, error held). Existing job-page tests needed `detailJobsFor` set, since they now open the detail through `Update`. No golden changed.

## Open issues
- The servecmd issues test uses the existing `listReader` fake rather than `github/fake`; it still checks the ListIssues call count.
- The cached PR on `CachedIssue` has no GitHub source yet; PR comes from job records.

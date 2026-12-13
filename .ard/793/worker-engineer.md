---
role: engineer
status: done
attempt: 1
---
The Done column in view 2 now lists only issues closed as completed in the last rolling 24 hours that ard worked on, newest closed first. Each card shows the PR, total cost and title, and the detail shows time taken, job breakdown and PR.

## Changes
- `internal/snapshot/issues.go`, `internal/servecmd/snapshot.go`: cached issues keep `ClosedAt` and `StateReason` (from the existing issues loop; no new GitHub call).
- `internal/state/jobs.go`: new `IssueJobStats` (first job time, per-stage counts, newest PR; scanner jobs ignored).
- `internal/snapshot/snapshot.go`: `FinishedView` is rebuilt from the closed cache (completed, within the window, `ard:` label or jobs). It carries title, close time, first job time, merged PR and stage counts. Cost is the issue's total over every job. `StateSource` gains `IssueJobStats`.
- `internal/ui/stages.go`, `detail.go`: Done card `#n  PR#p  done  $cost` (`-` when no PR), why line `took … · closed … ago · total … · N jobs: … · PR#…`, and a Finished block on the issue detail page. Duration uses the shared `remaining` formatter.
- `docs/proposal.md`: view 2 Done description and issues-loop paragraph updated.
- Tests and `stages-*` goldens updated.

## Testing
`go test ./...` passes. New or changed tests: `TestFinishedViews` (completed vs not_planned/duplicate, open issue with a done task, 24h boundary, no label or jobs, no PR, cost totals across stages, order), `TestIssueJobStats`, cache and `cachedIssue` field retention, `TestDoneColumnRolling24h`, `TestJobBreakdownOrder`, `TestDetailFinishedBlock`. The `TestIssuesAndCache` IssueUsage call counts changed because finished issues are no longer priced from ended jobs.

## Open issues
- The merged PR is the newest PR on the issue's job records, not read from GitHub, so an issue closed by a PR ard ran no job on shows `-`.
- "took" starts at the first job, since `ard:pending` queue time is not recorded.
- `o` opens the PR through the existing PR-card behaviour; the detail page shows the PR as text, not a link.

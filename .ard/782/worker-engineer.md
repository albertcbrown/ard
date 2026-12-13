---
role: engineer
status: done
attempt: 1
---
View 2's last column is now `Done · 24h`: it shows issues whose latest job ended done in the last 24 hours, rolling from the snapshot time, newest first, with a relative finish time and cost per card. Budget "today" keeps using the display-zone day.

## Changes
- internal/snapshot/snapshot.go: new `DoneWindow`, `FinishedView` and `Snapshot.Finished`; `Take` queries jobs ended since now-24h and builds it with `finishedViews`. The cost lookup is factored out of `issueViews` into `issueCost`; costs of issues already in today's set are reused so the shared cache is not keyed by two job sets.
- internal/ui/stages.go: column title `Done · 24h`, strip label `24h`; the column is built from `Finished`, each card showing `2h 5m ago` (shared `remaining` formatter), cost, and the finish time in the why line.
- docs/proposal.md: view-2 description updated.
- Tests: `TestFinishedWindow` (23h59m in, 24h boundary in, 24h01m out, across midnight, running/failed latest out, newest first, DayFrom unchanged); `TestDoneColumnRolling24h`; `TestIssuesAndCache` call counts adjusted for the extra finished issue; the stage goldens were regenerated.

## Testing
`go vet ./...`, `gofmt -l` and `go test ./...` all pass (the `make` target itself timed out in the tool, so I ran its parts directly). No network.

## Open issues
- The source is still "latest job ended done". Narrowing to issues closed as completed and their merged PRs (the later owner decision) is not implemented, because the closed-issue cache has no close time.
- Cards read `2h 5m ago` (the shared formatter), not `2h ago`.

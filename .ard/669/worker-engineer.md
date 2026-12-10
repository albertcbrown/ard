---
role: engineer
status: done
attempt: 1
---
Adds the data behind the command center's cost and ETA views: spend per period (session, today, total), live per-job cost, median-based ETAs for running, queued and paused work, and a running-row fix that shows the PR next to the issue.

## Changes
- `internal/state/jobs.go`: `RoleDurations`, the last N ended durations of a role (newest first, limit-stopped jobs excluded).
- `internal/snapshot/eta.go` (new): `Median` (needs 3 samples, uses the last 20), `RunningETA`, `QueuedETA`, `ResumeAt`.
- `internal/snapshot/snapshot.go`: `SpendPeriod` with a `Period` and `Any` (false before the first step, shown as `-`); session spend from a second `SpendSince(SessionStart)`; `Session` and `Today` on the spend view and per role; `Period: "total"` on issues; `RunningJob` gains `LiveCostUSD`, `Title`, median and ETA; new `Snapshot.Queued` and `Snapshot.Paused`; medians fetched once per distinct role per Take; `StateSource` gains `RoleDurations`; optional `Sources.Title` and `SessionStart`.
- `internal/servecmd/snapshot.go`: sets `SessionStart` at serve start.
- `internal/ui/view.go`: running rows show the PR, elapsed/timeout (`/?` when none) and live cost. Goldens updated.
- Tests: `eta_test.go`, `TestRoleDurations`, and a PR on the UI fixture.

## Testing
`go test ./internal/snapshot ./internal/state ./internal/ui ./internal/servecmd` pass; `go vet ./...` is clean; gofmt clean. Added tests for the median, running and queued ETA with a fake clock, paused resume, Take with fixture jobs, the review row mapping (issue 530, PR 628; scanner row 0), and a real-store test that session and today totals equal `SpendSince`, live cost updates after `RecordStepUsage` (nil before), and the clock is before the session start. `make lint` stops at a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a fixture I did not touch; the full `go test ./internal/...` run timed out here, so only the packages above were run.

## Open issues
- The mapping cause: state stores both Issue and PR correctly for review jobs (`internal/reviewer/run.go:112`, `internal/snapshot/snapshot.go`); the snapshot passed them through, and the UI showed only the issue. The fix is in the UI row, which now prints the PR too. I could not reproduce a wrong issue number in the data.
- Row titles: state holds no issue titles, so `RunningJob.Title` is filled only from the optional `Sources.Title`, which is not wired yet (empty).
- `Any` is derived from `USD != 0 || Unpriced != 0`, as `Spend` has no step count.
- Queued ETAs use the pool's loop-to-class map (review→reviewers, worker→workers, triage→triage, scanner→scanners) and `cfg.Intervals`; the next tick is the loop's last tick start plus its interval.

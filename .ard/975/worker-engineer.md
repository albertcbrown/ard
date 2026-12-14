---
role: engineer
status: done
attempt: 1
---
Adds open-PR polling to the mirror (head, draft, mergeable state, reviews without bodies, check summaries), a checks-green event that wakes the merger, and moves prwatch onto the mirror so it no longer lists every PR with `state=all`.

## Changes
- `internal/mirror/mirror.go`: PR fields on `Item` (refs, merged, mergeable, `Reviews`, `Checks`), `ApplyPRs`, `SetPRDetail`, `PRs()`; the delta poll keeps these fields when it overwrites an item.
- `internal/mirror/events.go`: new `KindPR` event with head, checks from/to and reviews-changed.
- `internal/mirror/prpoll.go` (new): `PRPoller` polls open PRs with an ETag, reads reviews and checks only for wanted PRs whose head or updated_at changed, and re-reads pending checks every 60 s, even on a 304. Detail errors keep the old data and log `mirror.pr_detail_failed`.
- `internal/servecmd/mirror.go`: runs the PR step after the issue poll (its failure does not mark the mirror stale); checker uses `prgate.EvalChecks` with cached required-check rules and App ids; wanted PRs are worker branches and PRs with a review label.
- `internal/servecmd/dispatch.go`, `internal/controller/approvals.go`: `WakeChecksGreen` wakes the merger when a ready PR's checks are green (or a draft becomes ready / reviews change while green).
- `internal/prwatch/loop.go`, `internal/servecmd/prwatch.go`: `ListPRs` removed from the reader; open PRs and closed PRs come from the mirror; a closed PR with an unsettled row is read once with `GetPR`; nothing happens until the mirror is loaded.
- `docs/proposal.md`: prwatch, merger and pool paragraphs updated.

## Testing
`go vet ./...` and `go test ./...` pass. `make lint test` timed out in my sandbox, so I did not see its lint step. Added tests for PR poll storage, 304, changed-only reads, the 60 s pending re-read, the want filter, error handling, the checks-green event (and none before load), the dispatcher wake (ready, draft, red), prwatch with no listing, an unloaded mirror and the closed window.

## Open issues
- The merger keeps its live open-PR listing and merge-time reads, as the issue says.
- A PR closed before the 7-day window is no longer seen by prwatch; it acts only on PRs it saw open.
- I did not factor the App-id lookup out of prwatch; the mirror checker has its own small cache.

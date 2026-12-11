---
role: engineer
status: done
attempt: 1
---
Rebuilds the dashboard's Budget & limits box: per-window countdown bars, session/24h/7d/30d spend from one indexed query per snapshot, `n/a (API key)` handling, and width/height-aware row dropping. This round merges main into the branch.

## Changes
- internal/state, internal/snapshot: `SpendPeriods` and `EarliestUsage`, 24h/7d/30d spend in the snapshot.
- internal/ui: new `limitRows` layout, tests and goldens.
- docs/proposal.md: view 1 paragraph describes the new box.

## Conflicts
- docs/proposal.md: kept this branch's view 1 paragraph and added main's new wording (issues need an `ard:` label; `-` idle rows and the stage-label explanation).
- internal/ui/testdata/dashboard-{idle,busy}-200x60.golden: not conflicted, but main's issue-row change altered the rendering, so I regenerated them with `-update`.

## Testing
After the merge, `go build ./...` and `go test` for internal/ui, snapshot, state and servecmd pass. The two 200x60 goldens failed first and were regenerated. I did not run the linter.

## Open issues
- docs/proposal.md-e is a stray file that came in from main; it is not part of this change and a maintainer may want to remove it.

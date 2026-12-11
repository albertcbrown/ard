---
role: engineer
status: done
attempt: 1
---
Command center ETAs now show live time remaining (`6s`, `1m 4s`, `2h 5m`, `1d 3h`) instead of a UTC clock time, and a job past its median shows `overdue …` instead of sitting at `0s`.

## Changes
- `internal/ui/eta.go` (new): shared `remaining` formatter (reusable by #737), `etaRemaining` and `absUTC`.
- `internal/snapshot/eta.go`: `ETA.PastMedianAt`, set by `RunningETA` when elapsed exceeds the median; `At` keeps its clamp.
- Dashboard Running box, master-detail panel (`running, ends in ~6s`, `running, overdue …`), calm view, detail "Then" line (with dim `(23:41Z)` suffix, detail page only) and stages cards use the live `m.clock()`. Stages was not in the issue's list but printed the same UTC ETA. `buildStages` now takes `now`.
- Unknown (`~?`, `ETA ?`) and none (`n/a`) cases are unchanged.
- Test helper `model()` fixes the clock at the snapshot's `TakenAt`, so goldens are deterministic; detail and stages goldens regenerated.
- `docs/proposal.md`: ETA wording added to the command center paragraph (it had none).

## Testing
`go test ./internal/ui ./internal/snapshot` passes. Added `TestRemaining` (table), a tick test (1m 4s then 1m 3s), overdue tests in ui and snapshot, a master-detail tick/overdue/unknown test. Goldens regenerated with `-update`. Did not run `make lint`.

## Open issues
- The dashboard goldens did not change: their fixtures have no ETA in the rendered area.
- #737 had not added a helper, so this change introduces it.

---
role: engineer
status: done
attempt: 1
---
The daily digest now lists what shipped, what waits on a person and rollout progress, built from local state and the mirror only (no per-issue GitHub calls).

## Changes
- `internal/state/jobs.go`, `usage.go`: new `PRJobsBetween` (non-scanner jobs with a PR ended in a window, plus the issue's first triage job time) and `IssueCost`. No schema change.
- `internal/digest/render.go`: new `Shipped`, `Waiting on you` and `Progress` sections. Rows are numbers and label names only, capped at 20 with an "and N more" line, and an empty section prints `none`. Cost per merged PR and the median print `n/a` when there is no data.
- `internal/digest/digest.go`: `Mirror` dep and the new Store methods. Shipped is ard's merge events (human merges with `actor` are excluded) plus mirror issues closed as completed that day. Waiting is open mirror items by `ard:needs-human`, `ard:executor:failed`, `ard:needs-approval`, or a worker request awaiting `ard:approved` when `require_approval` is set. The digest event also records counts.
- `internal/servecmd/digest.go`: passes the mirror.
- `docs/proposal.md`, `docs/site/operations.md`: describe the sections, cap, `none` and the proxies.

## Testing
`make lint test`: all packages pass. The `go vet` line about `internal/roles/testdata/.../_x.go` is a fixture parse message, not a failure. New tests: state test for `IssueCost` and `PRJobsBetween` (unpriced steps, scanner excluded); table-driven render tests (empty, one row, 20 rows, 25 rows, unsafe reason); a loop test asserting rows, medians, the exclusion of human merges, and that titles, bodies and `@` never appear.

## Open issues
- "Waited" is the time since the item's last change (the mirror has no label-added time). "PR opened" is the end of the job that carried the PR, and "pending" is the first triage job's creation; both are documented as proxies.
- The "no human code edits" metric is not reported (not recorded locally); the docs say so.
- The awaiting-approval rule is the label rule from the issue and the config, not the snapshot's queue helper, to avoid importing snapshot.
- The loop test uses interface fakes for the store and mirror, not the GitHub fake or a real store.

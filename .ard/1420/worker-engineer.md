---
role: engineer
status: done
attempt: 1
---
Lets a triage role that ends blocked on open "Blocked by" links park the issue as `ard:waiting` instead of `ard:needs-human`, and re-runs triage when the blockers close. This round fixes the review findings: dropped-blocker escalation, missing tests and docs.

## Changes
- Close-out (`internal/closeout`): a blocked triage result with open in-repo links becomes `ard:waiting` (no `:done`), with a re-triage line and one `triage_blocked` event (none in dry-run). Fallbacks stay `ard:needs-human` with a reason line.
- Triage loop and candidates, stale closer, UI stages: skip `ard:waiting` issues; a triage-waiting issue is an Intake card.
- Approvals watch (`internal/controller`, `internal/servecmd`): releases triage-waiting issues from a live blocker read and escalates dropped blockers. `approvalRelease` is new and guards a nil reader.
- `docs/proposal.md`: approvals-watch paragraph covers the triage-waiting release.
- Tests: close-out waiting/no-wait/dry-run, stages board, stale closer, triage claim, release choice.

## Testing
`go vet` and `go test` pass on closeout, controller, servecmd, ui, triage and scanner packages. New tests: `waiting_run_test.go` (Run with a fake reader and store), stages Intake card, stale exclusion, triage mirror exclusion, `approvalRelease`.

## Review findings
- `internal/closeout/prepare.go:301`: fixed: added Run-level tests for waiting, no link, dropped blocker, read failure, unlinked prerequisite and dry-run.
- `internal/ui/stages.go:310`: fixed: added a board test for the Intake card.
- `internal/scanner/stale/stale.go:99`: fixed: added a test covering both queries.
- `internal/triage/candidates.go:65`: fixed: `ard:waiting` is in the excluded-label test and a mirror variant.
- `internal/servecmd/serve.go:890`: fixed: the branch choice is extracted into `approvalRelease`, nil-guarded and tested.
- `internal/servecmd/release_test.go:5`: fixed: import moved to the module group.
- `internal/controller/approvals.go:111`: fixed: a dropped blocker on a triage-waiting issue is checked before the open check; the test now expects issue 1 to be escalated.
- `docs/proposal.md:361`: fixed: paragraph updated.

## Open issues
None.

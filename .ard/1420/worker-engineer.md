---
role: engineer
status: done
attempt: 1
---
A triage role that ends `blocked` while its issue has open in-repo "Blocked by" links now leaves the issue at `ard:waiting` instead of `ard:needs-human`. ard re-requests the blocked roles itself when the last blocker closes as completed.

## Changes
- `internal/closeout`: new `OutcomeWaiting`. `waitDecision` (new `waiting.go`) reads the links live, also in dry-run. It waits only with an open in-repo blocker, none closed as not planned or duplicate, no cycle and no unlinked engineer `prerequisite`. Otherwise it keeps `needs-human` and adds a reason line to the comment. A waiting result keeps the request label, adds no `:done`, ends the comment with "ard re-triages this when #A, #B close." and appends one `triage_blocked` event (new in `internal/state`).
- `internal/labels`: `TriageWaiting` and `OutstandingTriage`; the `ard:waiting` description is widened and the catalogue golden updated.
- `internal/triage`: claim and candidate filters exclude `ard:waiting`.
- `internal/servecmd`, `internal/controller`: the release for a triage-waiting issue does a live blocker check, clears `ard:approved` and engineer `:done`, re-adds the outstanding requests, comments, and removes `ard:waiting` last. A new `ApprovalWatch.Dropped` hook escalates a dropped blocker with a comment, `ard:needs-human` and `ard:waiting` removed. Wiring is in `serve.go` and `reaping.go`.
- `internal/costs`, `internal/reaper`: `OutcomeWaiting` is handled beside `needs-human`.
- `internal/ui/stages.go`: a triage-waiting issue is an Intake card, never under Waiting on you. `internal/snapshot/blocking.go` has the new clear text, and the UI help goldens are updated.
- `internal/scanner/stale`: both queries exclude `ard:waiting`.
- Docs: `docs/proposal.md` and the site pages (labels, index, troubleshooting, roles/triage, getting-started, command-center).

## Testing
Ran `go test ./...`; all pass. Added tests for `waitDecision` (waits, no links, closed blocker, cycle, prerequisite, read failure), the comment line and header, `labels.TriageWaiting`, release (lead, non-lead, engineer `:done`, open blocker, failed read) and the dropped-blocker hook and watch.

## Open issues
- No end-to-end test through `Prepare`/`Run` on the GitHub fake, and none for the claim filter, the stale closer, the stage board or dry-run ledger-only behaviour. Those paths are covered by unit tests of their pieces and existing suites only.
- Cycle detection is a small local walk in `closeout`, because `internal/deps` imports `closeout`.
- The triage-waiting stage-board card lists open blocker names from the snapshot's `Blockers`.

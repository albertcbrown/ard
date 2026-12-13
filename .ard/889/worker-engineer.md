---
role: engineer
status: done
attempt: 1
---
The triage gate now removes a stale `ard:pending` label when the lead's `:done` label is present, so a re-applied label (the regate instructions cause it) no longer blocks the worker forever. Approved issues the gate skips or waits on now log their reason at info.

## Changes
- `internal/triage/fanin.go`: in `gateIssue`, remove `ard:pending` when the lead is done and no other triage role is still to run; log `triage.gate_stale_pending`. Dry-run logs `triage.would_remove_label` and writes nothing. Approved skips and waits log at info.
- `internal/triage/intake.go`: `withoutLabel` helper.
- `internal/triage/fanin_test.go`: `TestGateStalePending` (start, regate-then-approved, dry-run, RemoveLabel failure, needs-human) and `TestGateApprovedSkipLogsReason` (wait and skip, approved vs not).
- `docs/proposal.md`: documents the stale-pending removal and the info logs.

## Testing
`go test ./internal/triage/`, `go vet` and `gofmt -l` on the package: all pass.

## Review findings
- `internal/triage/fanin_test.go:578`: fixed: added the dry-run case and the RemoveLabel failure case (error returned, no worker label, pending stays).
- `internal/triage/fanin.go:267`: fixed: added dry-run cases that reach `fSkip` for approved and unapproved issues and assert the `triage.gate_skip` log.

## Open issues
- `make lint` was not run; the reviewer reported an unrelated parse failure in a testdata file.

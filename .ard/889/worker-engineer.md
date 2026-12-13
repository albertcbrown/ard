---
role: engineer
status: done
attempt: 1
---
The triage gate now removes a stale `ard:pending` label when the lead's `:done` label is present, so a re-applied `ard:pending` no longer blocks the worker gate. Approved issues that the gate skips or waits on now log their reason at info.

## Changes
- `internal/triage/fanin.go`, `internal/triage/intake.go`: the gate removes the stale `ard:pending` and logs `triage.gate_stale_pending`. In dry-run it only logs. Skip and wait reasons are logged at info for approved issues.
- `internal/triage/fanin_test.go`: tests for the stale-pending cases.
- `docs/proposal.md`: documents the stale-label handling and the new logging.

## Testing
The failed run was `make lint test`. The only failing test was `TestContainerCPUThroughDocker` in `internal/executor/local`, which timed out on `docker stats` because Docker is not usable in this environment. It is unrelated to this change, so I changed no code. `go test ./internal/triage/` passes. All other packages passed in the logged run.

## Open issues
- `TestContainerCPUThroughDocker` needs a working Docker daemon and fails here without one.

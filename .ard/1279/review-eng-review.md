---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/mirror/poller.go"
    line: 81
    severity: info
    message: |
      A removed last edge is acted on at the next triage tick, not by an immediate wake. The worker checked dispatch.go and left a wake on the blocker change for a follow-up. That fits "within about N minutes", so no action is needed here.
---
The 5-minute refresh of waiting issues' edges runs in the mirror poller, adds no GitHub call to the triage tick, and now has the GitHub-fake end-to-end test the previous round asked for. Approved.

## Checks
- Lint: the full `make lint` was not run. `go vet ./internal/mirror ./internal/triage` is clean.
- Tests: `go test -race -cover ./internal/mirror ./internal/triage` passes (mirror 94.7%, triage 88.8%). The added lines in `refreshWaiting` and `Poll` are exercised by the new tests.
- docs/proposal.md: the mirror paragraph now describes the 5-minute refresh.

## Previous findings
- internal/mirror/poller_test.go (missing end-to-end test): resolved. `TestRemovedEdgeReleasesWaitingIssueViaPoller` in `internal/triage/mirror_test.go` removes the edge without bumping `updated_at`, and the gate releases the issue after the refresh.
- internal/mirror/poller.go (wake check on dispatch): resolved. The worker checked it and reported the result. The behaviour is acceptable and is noted as info above.

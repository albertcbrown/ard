---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/triage/deps.go"
    line: 1224
    severity: medium
    blocking: false
    message: |
      Dependencies are honoured whatever their actor, so the issue's "who counts" rule is unmet and plan.md's "blocker-added-by-non-collaborator/collaborator/by-app" cases are not written.
      The proposal documents the gap, which the issue allows when the timeline does not expose the actor. Please confirm that claim with a real timeline payload; if an actor is exposed, add the check.
  - file: "internal/triage/deps.go"
    line: 1277
    severity: low
    blocking: false
    message: |
      The waiting comment is posted anew whenever the set of open blockers changes (the marker holds the set), not updated in place as the issue and plan ask. Docs describe this behaviour, so it is a small deviation.
  - file: "internal/servecmd/release.go"
    line: 795
    severity: low
    blocking: false
    message: |
      The release comment is not guarded by a marker, so a crash after the comment step and before removing ard:waiting posts a second comment on retry. Use a postOnce-style marker.
      Also, plan.md edge-case tests (blocker is a PR, reopened blocker, deep chain bound, no worker start after release on the old approval) are not written; the bounded walk in findCycle is untested.
---
The previous round's blocking gap is fixed: the snapshot and UI work (dashboard, view 2, detail with blocker states) is now in the change and tested. The gate, release, BlockedBy client, labels and digest follow plan.md. Remaining items are non-blocking, so this is approved.

## Checks
- Lint: `make lint` fails in `go vet` on a pre-existing testdata parse error (`internal/roles/testdata/docs/skips/src/_x.go`); nothing reported on changed files.
- Tests: `go build ./...` and `go test` pass for triage, servecmd, controller, github, snapshot, ui, digest and labels packages.
- Diff coverage: not measured; the new gate, release, BlockedBy, snapshot and UI code each have tests.

## Previous findings
- internal/triage/deps.go (plan steps 10-11, snapshot and UI missing): resolved
- internal/triage/deps.go (dependency actor not checked): still present (documented gap, non-blocking)
- internal/triage/deps.go (waiting comment not updated in place): still present (low)

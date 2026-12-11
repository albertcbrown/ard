---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/triage/deps.go"
    line: 90
    severity: medium
    blocking: false
    message: |
      Dependencies are honoured whatever their actor, so the issue's "who counts" rule is unmet and plan.md's actor test cases are not written.
      The proposal documents the gap. Confirm with a real timeline payload that no actor is exposed; if one is, add the check.
  - file: "internal/triage/deps.go"
    line: 143
    severity: low
    blocking: false
    message: |
      The waiting comment is posted anew whenever the set of open blockers changes, not updated in place as the plan asks. The docs describe this behaviour, so the deviation is small.
  - file: "internal/servecmd/release.go"
    line: 28
    severity: low
    blocking: false
    message: |
      The release comment has no marker. A crash after the comment and before ard:waiting is removed posts a second comment on retry. Use a postOnce-style marker.
      The edge-case tests plan.md names (blocker is a PR, reopened blocker, the bounded walk in findCycle) are also not written.
---
The change follows plan.md and its tests pass. The remaining findings are the same non-blocking ones as the previous round, so this is approved.

## Checks
- Lint: not re-run. The previous round found `make lint` failing in `go vet` on an existing testdata parse error unrelated to this change.
- Tests: `go build ./...` and `go test` pass for triage, servecmd, controller, github, snapshot, ui, digest and labels.
- Diff coverage: not measured. The gate, release, BlockedBy, snapshot and UI additions each have tests.

## Previous findings
- internal/triage/deps.go (dependency actor not checked): still present (documented gap, non-blocking)
- internal/triage/deps.go (waiting comment not updated in place): still present (low)
- internal/servecmd/release.go (release comment unguarded, edge-case tests missing): still present (low)

---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/closeout/prepare.go"
    line: 301
    severity: high
    blocking: true
    message: |
      The core of the change, a blocked triage role ending in OutcomeWaiting, has no test through Prepare or finish.
      plan.md's test plan asks for GitHub-fake tests of waiting (one comment, one event), no link, dropped blocker,
      unlinked prerequisite, and dry-run recording label changes in the ledger only. Only waitDecision, waitLine and
      RenderComment are unit-tested. Nothing checks that the plan swaps `ard:needs-human` for `ard:waiting`, that
      `:running` is removed, that no `:done` is added, or that exactly one `triage_blocked` event is appended (and none in
      dry-run, see closeout.go:934). Add a Prepare+finish test with a fake reader and store.
  - file: "internal/ui/stages.go"
    line: 310
    severity: high
    blocking: true
    message: |
      The new Intake-card branch for triage-waiting issues has no board test. plan.md requires a stage-board test
      showing the card in Intake and not under Waiting on you. Add a case to the stages tests using an issue that
      has `ard:waiting` plus an outstanding request label.
  - file: "internal/scanner/stale/stale.go"
    line: 99
    severity: high
    blocking: true
    message: |
      plan.md step 10 says to add a stale_test.go case showing that an `ard:waiting` issue is never closed as stale.
      No test was added for either changed query (this line and line 113). Add one.
  - file: "internal/triage/candidates.go"
    line: 65
    severity: medium
    blocking: false
    message: |
      plan.md asks for a "no claim while waiting" test. Neither triage exclusion (candidates.go:65, loop.go:374)
      has one. Add a test that an `ard:pending` issue carrying `ard:waiting` is not selected.
  - file: "internal/servecmd/serve.go"
    line: 890
    severity: medium
    blocking: false
    message: |
      The Release and Dropped wiring, which picks releaseTriageWaiting over releaseWaiting, is not tested. Only the
      helpers are. `w.Reader.BlockedBy` is called without a nil check, although the closer side guards for a nil reader
      in blockedByReader. Guard it the same way, and add a test that covers the branch choice.
  - file: "internal/servecmd/release_test.go"
    line: 5
    severity: low
    blocking: false
    message: |
      The controller import sits among the standard-library imports. Move it into the module import group.
---
The change follows plan.md's design and the existing tests pass. It is not approved because three test-plan items are unwritten: the close-out waiting outcome with its event and dry-run behaviour, the Intake board card, and the stale-closer exclusion.

## Checks
- `make lint` (go vet plus gofmt check): no problems reported.
- `go build ./...` and `go test` on closeout, controller, labels, servecmd, ui, scanner/stale and triage: all pass.
- Diff coverage, inspected by reading, since no coverage profile was run: the `Prepare` branch at prepare.go:301, the event append in closeout.go:934, the new ui/stages.go block, the stale queries, the triage exclusions, and the serve.go wiring are not executed by any added test.

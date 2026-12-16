---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "README.md"
    line: 18
    severity: low
    message: |
      The README table still says triage runs every "15 min", which this change made untrue.
      Change it to "1 min". docs/site/getting-started.md:97 has the same stale claim ("15 minutes by default").
---
The 1m triage default and the `loop.overrun` watchdog match the narrowed scope of the issue. The late-timer guard is sound and the previous round's blocking findings are fixed. Only a non-blocking stale doc remains.

## Checks
- Lint: the repo lint entry point was not run. I ran `go vet` on the controller and ui packages, which was clean. `gofmt -l internal` flagged only `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file the change did not touch.
- Tests: `go test` on controller, snapshot, ui, config and triage all pass.
- Diff coverage: not measured with a profile. I read the diff instead. `recordOverrun`, the scheduler watchdog, the snapshot field and both UI branches each have a test.

## Previous findings
- docs/proposal.md: resolved. Both 15-minute mentions now say 1 minute and the watchdog paragraph was added.
- internal/controller/scheduler_test.go: resolved. TestNoOverrunForFastTick, TestRecordOverrunIgnoresEndedTick, the clear-after-release check, the snapshot test and the UI tests were added.
- internal/controller/controller.go: resolved. The comment on `recordOverrun` explains the guard.

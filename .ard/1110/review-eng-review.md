---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "docs/proposal.md"
    line: 277
    severity: medium
    blocking: true
    message: |
      The docs still say triage polls "every 15 minutes by default", which the change made untrue.
      Plan step 1 names docs/proposal.md:277 and :549 ("triage every 15 min"); only the intervals line (:497) was edited.
      Update both to 1 minute. The plan also asked for a sentence on the watchdog in the scheduler section of proposal.md; none was added.
  - file: "internal/controller/scheduler_test.go"
    line: 556
    severity: high
    blocking: true
    message: |
      The plan's test plan lists tests that were not written: TestNoOverrunForFastTick (a fast tick logs no loop.overrun, and the stopped timer never fires), TestDefaultTriageInterval in internal/config, TestCountdownOverrun in internal/ui, and a snapshot test that TickInfo.Overrun reaches TickView.Overrun.
      The new UI branches (view.go countdown, dashboard.go tickText) and the snapshot copy have no test.
      Also add a check that Overrun is cleared once the blocked tick is released (close(block) is called, but Overrun is not checked afterwards). The late-timer guard in recordOverrun is untested too.
  - file: "internal/controller/controller.go"
    line: 363
    severity: low
    message: |
      recordOverrun relies on c.active[loop] rather than the tick's End time to reject a late timer. This is fine, but a short comment would explain why watchdog.Stop() racing with the callback cannot set Overrun after the tick ended.
---
The 1m default and the watchdog are implemented and the changed packages' tests pass. The change needs work because several test plan cases were never written and proposal.md still says triage runs every 15 minutes in two places.

## Checks
- `go test ./internal/controller ./internal/config ./internal/triage ./internal/ui ./internal/snapshot`: all pass.
- Lint and coverage: not run, to stay in budget. By reading the code, the new UI and snapshot branches are not executed by any test.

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
      Docs still say triage polls "every 15 minutes by default", which the change made untrue.
      Line 549 also still says "triage every 15 min". Only the intervals line (497) was edited.
      Update both to 1 minute. The plan also asked for a watchdog sentence in the scheduler section of proposal.md; none was added.
  - file: "internal/controller/scheduler_test.go"
    line: 556
    severity: high
    blocking: true
    message: |
      Test plan cases are still not written: TestNoOverrunForFastTick (a fast tick logs no loop.overrun), a UI test for the new "overrun" branches (internal/ui/view.go countdown, dashboard.go tickText), and a snapshot test that TickInfo.Overrun reaches TickView.Overrun.
      TestWatchdogLogsOverrunOnce also never checks that Overrun is cleared after close(block), and the late-timer guard in recordOverrun is untested.
  - file: "internal/controller/controller.go"
    line: 363
    severity: low
    message: |
      recordOverrun relies on c.active[loop] to reject a late timer. A short comment would explain why watchdog.Stop() racing with the callback cannot set Overrun after the tick ended.
---
The 1m default and the watchdog are implemented, but the previous round's blocking findings are still present: proposal.md still says 15 minutes in two places, and the UI, snapshot and fast-tick test plan cases are missing. This needs changes.

## Checks
- Lint and coverage: not run, to stay in budget. By reading the diff, the UI and snapshot additions are executed by no test (grep found no Overrun use in the added tests beyond the controller test).
- Tests were not re-run this round.

## Previous findings
- docs/proposal.md: still present (lines 277 and 549, and no watchdog sentence).
- internal/controller/scheduler_test.go: still present. Only TestWatchdogLogsOverrunOnce and the config and triage default updates exist; the other planned tests are missing.
- internal/controller/controller.go: still present (no comment added).

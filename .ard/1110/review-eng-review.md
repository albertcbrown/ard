---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/triage/loop.go"
    line: 29
    severity: high
    blocking: true
    message: |
      Plan steps 3 to 10 are not done: the core of the issue (a triage tick must work only from the mirror and never block on GitHub or the repo lock) is missing.
      Tick still calls Reader.Identity each tick, and sweep, fan-in, candidates, blockers and the admission checks still read live on the tick path. TickTimeout stays at 5m. The stall in the issue is therefore not fixed. Only the 1m interval is changed, and that makes a blocked tick more likely to hit the same hang. The worker's report admits this. Implement the mirror-only tick, the live re-read in the claimed job, and the repo-lock audit, or split the issue so this PR does not claim to resolve it.
  - file: "internal/triage/loop_test.go"
    line: 31
    severity: high
    blocking: true
    message: |
      The test plan cases for the issue's central behaviour were not written: TestTickMakesNoReaderCalls, TestTickStaleOrUnloadedMirror, TestClaimMirrorDisagrees, TestLockHeldDoesNotDelayTick, TestIdentityResolvedOnce, TestBlockersUnknownHolds, TestIntakeAndGateDedupe and the mirror Item.Issue round trip.
      The only triage test change is the changed default. Add these along with the implementation.
  - file: "internal/controller/scheduler.go"
    line: 140
    severity: low
    message: |
      The watchdog and its test look correct: one warning per tick, the AfterFunc is stopped when safeTick returns, and recordOverrun is guarded by tick count and active flag. A late-firing timer racing the tick end is benign. The overrun duration is shown on the view.go countdown, but the dashboard shows only "overrun".
  - file: "internal/config/defaults.go"
    line: 29
    severity: low
    message: |
      The 15m to 1m default is applied consistently in code, tests, golden and docs. The .ard/config.yaml comment still says 15m. That file is maintainer-owned, so the worker correctly left it for a human.
---
The PR delivers only the 1m default and the overrun watchdog. The mirror-only tick, the live re-read in the claimed job and most of the planned tests are missing, so the stall in the issue is not fixed. Changes requested.

## Checks
- `go test ./internal/controller ./internal/config ./internal/triage`: pass.
- `make lint`: the output I saw was dependency downloads and one parse error, `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')', found 'EOF'`. That is a testdata file the change did not touch, so I treat it as pre-existing. I did not see a clean lint result.
- Diff coverage: not run. The added watchdog lines are executed by TestWatchdogLogsOverrunOnce. The dashboard `tickText` overrun branch and the `countdown` branch have no direct test.

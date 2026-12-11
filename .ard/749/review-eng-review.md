---
role: eng-review
status: done
attempt: 3
verdict: approve
findings:
  - file: "internal/servecmd/serve.go"
    line: 1029
    severity: medium
    blocking: false
    message: |
      `logZone` and `warnZoneChange` still have no test.
      Add a test that a changed config zone logs a single `display.timezone.changed` warning, and one for the startup `display.timezone` log line.
  - file: "internal/servecmd/digest.go"
    line: 9
    severity: low
    message: |
      Comments here and in internal/digest/digest.go:2 and :55, internal/digest/render.go:13 and internal/servecmd/budget.go:28 still say "UTC day". The day now follows the display zone, so reword them.
---
The Log tab UTC bug from the previous round is fixed. `internal/ui` now passes, including `TestNoHardCodedUTC`. Only non-blocking gaps remain, so I approve.

## Checks
- Lint: not run. The previous round showed `make lint` stopping on a pre-existing unparsable fixture.
- Tests: `go test -short ./internal/ui ./internal/timefmt ./internal/servecmd` passes.
- Diff coverage: the serve zone wiring (`logZone`, `warnZoneChange`) is still untested.

## Previous findings
- internal/ui/logtab.go (hard-coded UTC): resolved
- internal/servecmd/serve.go (zone wiring untested): still present
- internal/timefmt/timefmt.go (zone name "Local"): still present, low and non-blocking
- internal/snapshot/snapshot.go (stale comment): resolved
- internal/budget/budget.go (stale UTC comments): resolved

---
role: eng-review
status: done
attempt: 2
verdict: changes
findings:
  - file: "internal/ui/logtab.go"
    line: 283
    severity: high
    blocking: true
    message: |
      `TestNoHardCodedUTC` fails at Head: logtab.go:283 still uses `it.t.UTC().Format("15:04:05")` in the Log tab.
      The Log tab came from another change (#766) and the grep guard added here catches it. The log timestamps ignore the display zone, which the issue forbids. Format with the display zone (`timefmt.Current().ClockSec`, or the no-abbreviation variant for a tight cell), regenerate any affected golden, and rerun `go test ./internal/ui`.
  - file: "internal/servecmd/serve.go"
    line: 1029
    severity: medium
    blocking: false
    message: |
      Still present: `logZone` and `warnZoneChange` (and the startup resolve wiring) have no test.
      Add a test that a changed config zone logs a single `display.timezone.changed` warning, and one for the `display.timezone` startup log line.
  - file: "internal/timefmt/timefmt.go"
    line: 45
    severity: low
    message: |
      Still present: a zone taken from /etc/localtime has `String()` "Local", so the startup log shows `zone=Local`. Consider logging the abbreviation too.
  - file: "internal/snapshot/snapshot.go"
    line: 537
    severity: low
    message: |
      Still present: the comment says "ended today (UTC)", but the day is now the display zone's.
  - file: "internal/budget/budget.go"
    line: 141
    severity: low
    message: |
      Still present: comments say "UTC day start" here, at line 39, and in tokens.go:83. Reword them to the display zone.
---
The change matches plan.md, but the UI grep guard it adds fails at Head because `internal/ui/logtab.go` still formats times in UTC. That is blocking. The earlier non-blocking findings are unchanged.

## Checks
- Lint: not rerun. The previous round showed `make lint` stopping on a pre-existing unparsable fixture, `internal/roles/testdata/docs/skips/src/_x.go`.
- Tests: `go test -short` passes for timefmt, budget, config, digest and servecmd. `internal/ui` fails in `TestNoHardCodedUTC` (logtab.go:283).
- Diff coverage: the serve zone wiring is still untested.

## Previous findings
- internal/servecmd/serve.go (serve wiring untested): still present
- internal/timefmt/timefmt.go (zone name "Local"): still present
- internal/snapshot/snapshot.go (stale comment): still present
- internal/budget/budget.go (stale UTC comments): still present

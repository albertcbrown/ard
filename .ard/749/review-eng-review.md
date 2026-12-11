---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/servecmd/serve.go"
    line: 330
    severity: medium
    message: |
      When the first config load fails, serve keeps the system zone and never applies display.timezone once the config loads later; warnZoneChange only warns that a restart is needed.
      Until a restart the UI, budget day and GitHub text use a different zone than the owner configured. Re-resolve and call timefmt.Set when the config first becomes available, or document the limit.
  - file: "internal/servecmd/serve.go"
    line: 1036
    severity: medium
    message: |
      The new zone wiring (logZone, warnZoneChange, the ARD_TIMEZONE and config resolution in serveLoops) still has no test.
      Add a small test of warnZoneChange (changed zone warns once, same zone and bad name stay silent) with a capturing slog handler.
---
The change is unchanged on serve.go since the last round, so both earlier medium findings remain. Neither is a blocking bug, so this is approved.

## Checks
- Lint: not re-run this round; the previous round's `make lint` showed only a parse error in an untouched testdata file.
- Tests: `go test ./internal/timefmt ./internal/servecmd` pass.
- Diff coverage: no profile run; by reading, the serve.go zone helpers are not tested.

## Previous findings
- internal/servecmd/serve.go (late config load never applies display.timezone): still present.
- internal/servecmd/serve.go (zone wiring has no test): still present.

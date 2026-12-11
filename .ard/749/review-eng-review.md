---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/servecmd/serve.go"
    line: 334
    severity: medium
    message: |
      When the first config load fails, serve starts with the system zone and never applies display.timezone once the config loads later; warnZoneChange only warns that a restart is needed.
      Until a restart the UI, budget day and GitHub text then use a different zone than the owner configured. Re-resolve and call timefmt.Set when the config first becomes available, or document the limit.
  - file: "internal/servecmd/serve.go"
    line: 1036
    severity: medium
    message: |
      The new zone wiring (logZone, warnZoneChange, the ARD_TIMEZONE and config resolution in serveLoops) has no test.
      Add a small test of warnZoneChange (changed zone warns once, same zone and bad name stay silent) with a capturing slog handler.
---
The change adds display.timezone and ARD_TIMEZONE with env, config, system, UTC resolution, moves the UI, GitHub text, budget day and log timestamps onto a new timefmt package, and documents it. The tests I ran pass; the only gaps are the serve startup wiring, which has no test and ignores a config that loads late.

## Checks
- Lint: `make lint` printed only a parse error in internal/roles/testdata/docs/skips/src/_x.go, a testdata file the change does not touch. Nothing was reported on changed lines.
- Tests: `go test` on timefmt, budget, config, digest, ui, roles and servecmd all pass.
- Diff coverage: no coverage profile was run. By reading, timefmt, config and budget are tested; the serve.go zone helpers are not.
- Remaining `.UTC()` calls in non-test code are storage, parsing or machine-facing, as the issue allows.

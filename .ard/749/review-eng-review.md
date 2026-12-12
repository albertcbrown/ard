---
role: eng-review
status: done
attempt: 2
verdict: approve
findings:
  - file: "internal/reaper/finish.go"
    line: 292
    severity: low
    blocking: false
    message: |
      The "until" log attribute still uses `cause.ResetsAt.UTC()`, so this value in serve.log stays UTC while the record time follows the display zone.
      Use `timefmt.Current().In(...)` if this line counts as user-facing. It is not blocking.
---
The change adds the zone resolution package, the `display.timezone` config key with load-time validation, an `ARD_TIMEZONE` override, and switches the UI, comment, digest and log call sites to it. The targeted tests pass and I found no blocking problems.

## Checks
- Lint: `make lint` could not complete here, because it stopped while downloading modules. I used the fallback: `go vet` on timefmt, servecmd and ui reports nothing, and `gofmt -l internal` lists no files.
- Tests: `go test` on timefmt, ui, config, budget, digest, servecmd and roles passes.
- Grep: no `.UTC()` call is left in `internal/ui` outside tests. The remaining `.UTC()` calls in closeout/usage.go are RFC3339 values for storage, so they should stay UTC.
- Diff coverage: no profile run. The new timefmt, config, budget, digest, servecmd and ui zone tests cover the new code by reading.

## Previous findings
- internal/servecmd/serve.go (zone applied at first config load): resolved.
- internal/servecmd/serve.go (zone wiring untested): resolved.

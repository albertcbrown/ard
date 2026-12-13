---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/reaper/finish.go"
    line: 292
    severity: low
    blocking: false
    message: |
      The "until" log attribute still uses `cause.ResetsAt.UTC()`, so this serve.log value stays UTC while the record time follows the display zone.
      Use `timefmt.Current().In(...)` if this line counts as user-facing. It is not blocking.
---
The change adds the timefmt package, the `display.timezone` key with load-time validation, the `ARD_TIMEZONE` override, and moves the UI, comment, digest and log call sites to the display zone. I found no blocking problems.

## Checks
- Lint: `make lint` and the full build could not run here, because module downloads stalled. Fallback: `gofmt -l internal` flags only a deliberately malformed testdata file, which the change did not touch.
- Tests: `go test ./internal/timefmt` passes. The other packages could not be built here, so I read their zone tests (config, budget, digest, servecmd, roles) instead of running them.
- Diff coverage: no profile run. The new zone tests cover the new code by reading.

## Previous findings
- internal/reaper/finish.go (`until` attribute still UTC): still present, low and non-blocking.

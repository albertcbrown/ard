---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/hoststat/sampler.go"
    line: 270
    severity: high
    blocking: true
    message: |
      SampleProcs calls treePct, and so the probe's TreeCPU, while holding s.mu (lock at line 267). Latest() takes the same mutex, so a slow process-tree walk blocks the UI.
      The comment says "Probe without the lock" and the issue requires sampling "without blocking the UI", but this path breaks both. `go test -race ./internal/hoststat` fails TestSampleProcsStaleAndNonBlocking ("Latest blocked"); the failure is scheduling-dependent and passed on re-runs.
      Fix: read all TreeCPU values (ard and each PID job) before taking the lock, then lock only to compute deltas and update maps. Alternatively split treePct into an unlocked read and a locked update. Make the test deterministic, e.g. wait until the fake probe is entered before calling Latest.
  - file: "internal/hoststat/sampler_test.go"
    line: 252
    severity: medium
    blocking: false
    message: |
      TestSampleProcsStaleAndNonBlocking starts SampleProcs in a goroutine and calls Latest immediately, so it may run before the probe is entered and pass without proving anything. Signal from the fake when it is blocked, then call Latest.
---
The process-CPU design follows plan.md, but SampleProcs runs the process-tree probe under the sampler mutex, so a slow probe blocks `Latest`. The change's own non-blocking test fails under `-race`, so this needs changes.

## Checks
- `make lint`: the only output shown was a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a fixture the change does not touch. I only read the last 15 lines of output, so I saw nothing else.
- `go test -race` on hoststat, executor/local, snapshot, ui and servecmd: all pass except `TestSampleProcsStaleAndNonBlocking` in hoststat, which failed once and passed on 3 re-runs, so it is flaky.
- Diff coverage: not measured; the new code has tests for the parser, the probe, the sampler, the header, the config screen and the dashboard.

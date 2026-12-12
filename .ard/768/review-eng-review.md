---
role: eng-review
status: done
attempt: 2
verdict: changes
findings:
  - file: "internal/hoststat/sampler.go"
    line: 270
    severity: high
    blocking: true
    message: |
      SampleProcs still calls the probe's TreeCPU while holding s.mu (lock at line 267; treePct at lines 270 and 283 calls s.procs.TreeCPU). Latest() takes the same mutex, so a slow process-tree walk blocks the UI.
      This is the previous round's blocking finding, unchanged. The comment "Probe without the lock" is true only for ContainerCPU. The issue requires sampling "without blocking the UI".
      Fix: read TreeCPU for "ard" and for every PID job before taking the lock, then lock only to compute deltas and update the maps. Split treePct into an unlocked read and a locked update.
  - file: "internal/hoststat/sampler_test.go"
    line: 248
    severity: medium
    blocking: false
    message: |
      TestSampleProcsStaleAndNonBlocking starts SampleProcs in a goroutine and calls Latest at once, so Latest may run before the probe is entered and the test passes without proving anything. Also, the fake's block applies only to TreeCPU, and the targets are nil, so only the ard read blocks. Have the fake signal when it is blocked, then call Latest.
---
The previous blocking finding is still present: SampleProcs runs the process-tree probe under the sampler mutex, so a slow probe blocks `Latest` and the UI. The rest follows plan.md and the issue, and is tested.

## Checks
- `go test -race -count=5 -run SampleProcs ./internal/hoststat`: passes. The test cannot detect the lock problem (see the medium finding).
- Lint and diff coverage: not rerun this round; the code was only read. The new code has tests for the parser, the probe, the sampler, the header, the config row and the Running column.

## Previous findings
- internal/hoststat/sampler.go (TreeCPU under s.mu): still present.
- internal/hoststat/sampler_test.go (non-deterministic non-blocking test): still present.

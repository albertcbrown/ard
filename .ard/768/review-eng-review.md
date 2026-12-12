---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/servecmd/snapshot.go"
    line: 186
    severity: medium
    blocking: false
    message: |
      jobTargets (stored handles to host pids or containers, with the verified-pid check) and containerCPU still have no test.
      The sampler and the probe are tested with fakes, but this wiring is not.
      Add a test with a fake store holding one docker handle, one host handle with a wrong start time and one with a bad handle, and check which targets come out.
  - file: "docs/proposal.md"
    line: 36
    severity: low
    blocking: false
    message: |
      The docs say the first reading of any job shows `-`. A Docker job shows a value at its first sample, because `docker stats` is already a rate; only host trees need two samples.
      Either say so in the docs or ignore the first Docker reading.
---
The change adds a separate 2 s sampler for ard and job CPU, a docker stats call in the executor, UI columns and the docs update, and it matches the issue. Approved: the two earlier non-blocking findings are still open, but neither is a bug.

## Checks
- Lint: not rerun. Last round `make lint` failed only on an unrelated testdata fixture, and the worker reports the same.
- Tests: `go test` on hoststat, executor/local, snapshot and ui passes.
- Diff coverage: not rerun. The servecmd wiring (`jobTargets`, `containerCPU`) is still executed by no test. The rest of the added code is covered.

## Previous findings
- internal/servecmd/snapshot.go (jobTargets and containerCPU untested): still present
- internal/hoststat/sampler.go (docs say the first Docker reading shows `-`): still present, now reported against docs/proposal.md

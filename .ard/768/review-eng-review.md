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
      jobTargets (stored handles to host pids or containers, with the verified-pid check) and containerCPU have no test.
      The sampler and the probe are tested with fakes, but this wiring is not.
      Add a test with a fake store holding one docker handle, one host handle with a wrong start time and one with a bad handle, and check which targets come out.
  - file: "internal/hoststat/sampler.go"
    line: 296
    severity: low
    blocking: false
    message: |
      The docs say the first reading of any job shows `-`. A Docker job shows a value at its first sample, because `docker stats` is already a rate; only host trees need two samples.
      Either say so in docs/proposal.md or ignore the first Docker reading.
---
The change adds a separate 2 s sampler for ard and job CPU, a docker stats call in the executor, UI columns and the docs update, and it matches the issue. Approved: the only gaps are a missing wiring test and a small docs mismatch.

## Checks
- Lint: `make lint` timed out after 2 minutes. It failed on an unrelated testdata file (`internal/roles/testdata/.../_x.go`). I ran `go vet` on hoststat and servecmd instead, and it was clean.
- Tests: `go test -cover` on hoststat (86.3%), executor/local (83.8%), snapshot (92.7%) and ui (92.9%) all pass.
- Diff coverage: `jobTargets` and `containerCPU` in servecmd are never executed by a test. The rest of the added code is covered by the new tests.
- I did not run servecmd tests or the whole suite.

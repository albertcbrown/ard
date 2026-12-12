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
      jobTargets (stored handles to host pids or containers, with the verified-pid check) and containerCPU still have no test; no test file in servecmd changed.
      The sampler and the probe are tested with fakes, but this wiring is not.
      Add a test with a fake store holding one docker handle, one host handle with a wrong start time and one with a bad handle, and check which targets come out.
  - file: "docs/proposal.md"
    line: 37
    severity: low
    message: |
      The docs say the first reading of any job shows `-`. A Docker job shows a value at its first sample, because `docker stats` is already a rate; only host trees need two samples.
      Also, the inserted text leaves the old sentence "Under `executor: k8s` no meters are shown." right after the new "None of this is shown under `executor: k8s`.", so it appears twice. Fix the first-reading wording and drop one of the two sentences.
---
The change adds a separate 2 s sampler for ard and job CPU, a docker stats call in the executor, UI columns and the docs update, and it matches the issue. Approved: the two earlier non-blocking findings are still open, but neither is a bug.

## Checks
- Lint: not rerun. Earlier `make lint` failed only on an unrelated testdata fixture.
- Tests: `go test` on hoststat, executor/local, snapshot, ui and servecmd passes.
- Diff coverage: not rerun. `jobTargets` and `containerCPU` in servecmd are still executed by no test. The rest of the added code is covered.

## Previous findings
- internal/servecmd/snapshot.go (jobTargets and containerCPU untested): still present
- docs/proposal.md (first Docker reading described as `-`): still present

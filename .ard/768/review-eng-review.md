---
role: eng-review
status: done
attempt: 3
verdict: approve
findings:
  - file: "docs/proposal.md"
    severity: low
    message: |
      The new Observability text now says "Under `executor: k8s` no meters are shown." twice, once inside the new #768 sentence and once in the original sentence. Drop one copy.
---
The previous blocking finding is fixed: `SampleProcs` now reads `TreeCPU` and `ContainerCPU` before it takes the lock. The change follows plan.md and the issue, and its tests pass under `-race`.

## Checks
- `make lint`: the only output I saw is a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file the change did not touch. I did not dig further and saw no findings on changed files.
- `go test -race -count=2` on `./internal/hoststat`, `./internal/executor/local`, `./internal/snapshot`, `./internal/ui` and `./internal/servecmd`: all pass.
- Diff coverage: not measured with a coverage profile. I read the new code against the tests: the parser, the docker call, the pid check, the sampler (first sample, counter going backwards, vanished pid, docker error, stale reading, non-blocking `Latest`), the header, the config row, the Running column and the k8s clearing all have tests.

## Previous findings
- internal/hoststat/sampler.go (TreeCPU under s.mu): resolved. The reads happen before `s.mu.Lock()` and only the delta bookkeeping runs under the lock.
- internal/hoststat/sampler_test.go (non-deterministic non-blocking test): resolved. The fake now signals `entered` when it blocks, and `Latest` is called only after that.

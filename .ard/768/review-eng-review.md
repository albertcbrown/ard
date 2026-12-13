---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change matches the issue: it adds a separate 2 s process sampler, a Docker stats path through the executor, a Running CPU column, a header `(ard N%)` and a config row, plus the docs update. The unlocked probe calls, stale handling, k8s hiding and reused-pid check are correct and tested. Approved.

## Checks
- Lint: the repository's lint entry point was not run. I ran `go vet` on the five changed packages, and it was clean. `gofmt -l internal` only complained about an untouched testdata file.
- Tests: `go test -race` on hoststat, servecmd, ui, snapshot and executor/local passed.
- Diff coverage: not measured with a profile. Reading the diff, every new function (sampler, probe, docker stats parsing, jobTargets, containerCPU, header, dashboard column, config row) has a test, and the goldens are added.

## Previous findings
- docs/proposal.md (duplicated "no meters are shown" sentence): resolved. The Observability line is a single paragraph, and the CPU text is added once.

---
role: engineer
status: done
attempt: 1
---
Shows the CPU share of the ard controller and of each running agent job, sampled off the UI path by the hoststat sampler. Host jobs are read from their process trees; Docker jobs through `docker stats` run by the local executor.

## Changes
- `internal/hoststat`: new `ProcProbe` (gopsutil `process`, CGO-free), `JobTarget`/`JobCPU`, `HostView.ArdCPU/ArdCPUOK/Jobs`. `Sampler.SampleProcs` runs on its own ticker, smooths over 5 samples, drops departed jobs, goes stale after 3 intervals, and logs one `hoststat.probe_failed` warning for docker errors. Values are a share of the whole machine (percent of one core divided by logical CPUs).
- `internal/executor/local/docker.go`: `Local.ContainerCPU` (`docker stats --no-stream`, 5 s timeout), `ParseDockerStats`, `VerifiedPID` (rejects a reused pid by start time).
- `internal/servecmd/snapshot.go`: wires the probe and a job-target provider built from stored handles. No sampler runs under k8s.
- `internal/snapshot`: `RunningJob.CPU/CPUKnown`; ard CPU and jobs cleared under k8s.
- `internal/ui`: dim `(ard N%)` after cpu at 160+ columns (cut before any meter or sparkline is dropped); `ard cpu` row in the config Host section; CPU as the last column of a Running line (so a narrow box cuts it first), shown only when a host sampler is present and not hidden.
- `docs/proposal.md`: command-center paragraph updated.

## Testing
`go vet ./...` passes. `go test` passes for hoststat, snapshot, ui, servecmd and executor/... . Added: sampler table tests with a fake ProcProbe (steady 50% of a core on 4 CPUs gives 12.5, first sample, zero CPU count, counter reset, vanished pid, docker error with one warning, departed job, stale, blocked probe vs `Latest`), a real-probe smoke test, docker-stats parsing and fake-docker tests, pid-reuse test, snapshot k8s test, and UI header/config/dashboard tests including width checks.

## Open issues
- `make lint` reports a gofmt error for `internal/roles/testdata/docs/skips/src/_x.go`, an existing fixture I did not touch.
- No golden files changed: existing goldens have no ard CPU data, and I added no new goldens, only string/width assertions.
- CPU is a share of the whole machine, not percent of one core as `docker stats` prints it; a maintainer may prefer the latter.

---
role: engineer
status: done
attempt: 1
---
Adds the CPU share of the ard controller and of each running agent job (host process trees via gopsutil, Docker jobs via executor-side `docker stats`), shown in the header at 160+ columns, the Host section and a Running column. k8s shows none. This round makes the process-tree probe run without the sampler lock.

## Changes
- internal/hoststat/sampler.go: `SampleProcs` now reads `TreeCPU` for "ard" and every PID job before taking `s.mu`; `treePct` only updates state under the lock, so `Latest` never waits on a slow probe.
- internal/hoststat/sampler_test.go: the fake signals when `TreeCPU` blocks, and the non-blocking test waits for that before calling `Latest`.
- Earlier rounds (unchanged): hoststat types/probe, executor CPUStats, servecmd wiring, snapshot, UI header/config/dashboard, goldens, docs/proposal.md.

## Testing
`go vet` and `go test -race -count=3 ./internal/hoststat` pass. The full `make lint test` was not rerun this round.

## Review findings
- internal/hoststat/sampler.go:270: fixed: tree probes moved outside the lock.
- internal/hoststat/sampler_test.go:248: fixed: the test now waits until the probe is blocked, then checks `Latest`.

## Open issues
None.

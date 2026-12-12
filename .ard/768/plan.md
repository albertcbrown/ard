# Plan for #768

## Implementation

### Steps
1. `go.mod` / `go.sum` (no change expected): gopsutil v4.26.11 is already a direct dependency. Checked: `CGO_ENABLED=0 GOOS=darwin go build github.com/shirou/gopsutil/v4/process` succeeds (darwin uses purego, no cgo), so TECH_STACK.md's no-CGO rule holds. Add `process` only to `internal/hoststat/probe.go` (the one file that imports the probe library; keep that rule). Run `go mod tidy` offline only if it needs no download.
2. `internal/hoststat/types.go` (new types): `JobTarget{ID string; PID int; ProcStart string; Container string}` and `JobCPU{ID string; Pct float64; OK bool}`; add to `HostView`: `ArdCPU float64`, `ArdCPUOK bool`, `Jobs map[string]JobCPU`. Pct is in percent of one core summed over the tree, divided by logical CPU count, so it is a share of the machine (same scale as the cpu meter); document the choice.
3. `internal/hoststat/probe.go`: extend `Probe` (or add a second interface `ProcProbe`, preferred so existing fakes keep compiling) with `TreeCPU(ctx, pid int) (cpuSeconds float64, err error)` (process plus all descendants via `process.NewProcessWithContext`, `Children`, `Times`; a vanished pid is not an error, it is 0/ok=false) and `ContainerCPU(ctx, names []string) (map[string]float64, error)` implemented by running `docker stats --no-stream --format '{{.Name}} {{.CPUPerc}}'` through the executor (step 4), never from the UI. Also `NumCPU`.
4. `internal/executor/local/docker.go` (new method) and `internal/executor/executor.go` (new optional interface `Stats`): `type CPUStatter interface { CPUStats(ctx, hs []Handle) (map[string]float64, error) }` implemented by the local executor: host jobs report a tree cpu-seconds figure via the probe from the handle's `PID`/`ProcStart` (reject a reused pid by comparing start time as the existing code does), Docker jobs via `docker stats` for `Handle.Container`. The k8s executor does not implement it. Reuse the existing docker-invocation helper and timeouts (short ctx timeout, e.g. 5 s).
5. `internal/hoststat/sampler.go`: add `SampleProcs(ctx)` run on its own goroutine/ticker (every `CPUMemInterval`, separate from CPU/mem so a slow `docker stats` never delays them); targets come from a `func() []JobTarget` set with a new `Sampler.SetJobs`. Compute deltas of cpu-seconds over wall time for the controller (`os.Getpid()` tree) and each job; smooth with the existing 5-sample window; drop jobs that left; publish through `publish()` (atomic pointer, so `Latest` stays non-blocking). Stale rule like `Latest`: older than 3 intervals gives OK=false.
6. `internal/servecmd/snapshot.go` (`startHostSampler`, `hostSrc`): wire the target provider from the job store (`state` jobs with `Handle` JSON, decode `executor.Handle`) and the executor; skip entirely when executor mode is k8s (the snapshot already sets `Host.Hidden`; also clear `Jobs`/`ArdCPU`).
7. `internal/snapshot/snapshot.go` (`RunningJob`, `runningViews` ~line 523): add `CPU float64` and `CPUKnown bool` filled from `Host.Jobs[j.JobID]`.
8. `internal/ui/header.go` (`hostMeters`): at width >= 160 append a dim ` (ard N%)` to the cpu meter's full form only when `ArdCPUOK`; mid/compact forms, and narrower widths, are unchanged. Follow #765's rules: it is cut before a red/yellow meter is dropped.
9. `internal/ui/config.go` (`hostRows`): add a row `  ard cpu N%   jobs: <id/#issue> N% ...` (or `-` when unknown), hidden under k8s; use `Trunc` and sanitize.
10. `internal/ui/dashboard.go` (`jobLine`): add a CPU column after elapsed (`12%`, `-` when unknown), dropped first when the box is narrow, rows still exactly the box width.
11. `docs/proposal.md`: in the Observability / Command center paragraph, describe the ard and job CPU share, the executor-side docker stats, the 160-column `(ard N%)`, the Running column, the Host section, and that k8s shows none. Same PR.
12. Goldens: regenerate with the repository's golden update flag (see `internal/ui/ui_test.go`) after reviewing diffs in `internal/ui/testdata/*.golden` (80x24, 120x40, 200x60 and 18x8 must not overflow).

### Network inputs
None.

### Test plan
Command: `make lint test` (no network, no Docker).
- `internal/hoststat/sampler_test.go`: fake ProcProbe; table of cpu-second sequences giving expected pct (steady 50% of one core on 4 CPUs gives 12.5); first sample gives no value; pid vanished clears the job; docker probe error gives OK=false and one `hoststat.probe_failed` warning; stale after 3 intervals; a blocked probe does not block `Latest` (channel-gated fake).
- `internal/hoststat/probe_test.go`: parse of `docker stats` output lines (`ard-ID 12.34%`, `--`, garbage, empty).
- `internal/executor/local/local_test.go`: CPUStats with fake runner for docker and a reused pid (start time mismatch gives no value).
- `internal/snapshot/host_test.go`: Running jobs get CPU from the view; k8s gives none.
- `internal/ui/header_test.go`: `(ard 18%)` at 160 and 200 columns, absent at 159, absent when unknown or Hidden, ASCII mode.
- `internal/ui/config_test.go`, `dashboard_test.go` and goldens: Host row and Running column, narrow widths, no row wider than the terminal.
- Edge cases: zero CPU count, pid 0 in a handle, many jobs, control characters in role names.

### Risk
Medium. User-visible output changes in every golden; process-tree walking and `docker stats` add a subprocess every 2 s (mitigated by a separate goroutine, timeout and a skip when no Docker jobs run). No protected paths (.github/, .ard/config.yaml, scanners) are touched. No migration or security-sensitive code beyond reading pids from stored handles (validate pid > 1 and the start time). Concurrency: the new goroutine shares the sampler mutex.

### Size
L (roughly 600-900 changed lines including goldens). Files: internal/hoststat/{types,probe,sampler}.go and tests, internal/executor/executor.go, internal/executor/local/{docker,local}.go and tests, internal/servecmd/snapshot.go, internal/snapshot/snapshot.go and host_test.go, internal/ui/{header,config,dashboard}.go and tests, internal/ui/testdata/*.golden, docs/proposal.md.

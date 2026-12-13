# Plan for #849

## Implementation

### Steps
1. `internal/executor/local/local.go`: add `StatsTimeout time.Duration // default 5s` to `Options` (next to `BuildTimeout`), default it to `5 * time.Second` in `New` when <= 0 (new), add a `statsTimeout time.Duration` field beside `grace, buildTimeout` (line 66) and set it in the struct literal (line 146). Reason: makes the docker stats timeout injectable with no production change.
2. `internal/executor/local/docker.go:183`: in `ContainerCPU`, use `context.WithTimeout(ctx, l.statsTimeout)` instead of the literal `5*time.Second`. Keep the doc comment.
3. `internal/servecmd/hostcpu_test.go`: in `hostCPUWiring`, pass `StatsTimeout: 30 * time.Second` to `local.New` (add the `time` import). The `TestContainerCPUGoesThroughExecutor` fake docker script then has 30 s.
4. `internal/setupcmd/createapp_test.go` (`TestOpenBrowser/runs_opener`, line 419): change the 5 s deadline to 30 s.
5. `internal/ui/keys_test.go:62` (stub opener script poll, same pattern): change 5 s to 30 s.
6. Sweep result: other `time.Now().Add(...)` deadlines in tests (`internal/reviewer/run_test.go:236`, `internal/agentjob/job_test.go:198`) poll for in-process events, not exec'd scripts. The worker may raise them to 30 s only if trivial. Leave serve_test.go (10 s and 15 s) alone.
7. Run `make lint test`, then `go test -count=3 ./internal/setupcmd ./internal/servecmd ./internal/ui ./internal/executor/local`.

### Network inputs
None.

### Test plan
- `TestOpenBrowser/runs_opener` (internal/setupcmd/createapp_test.go): opener script writes the URL to the marker; expect pass, returning as soon as the marker appears.
- `TestContainerCPUGoesThroughExecutor` (internal/servecmd/hostcpu_test.go): fake docker prints `ard-1 40.00%`; expect 40 with no error. The `/bin/false` case still returns an error.
- The ui opener test in internal/ui/keys_test.go still passes.
- Optional new case in internal/executor/local (docker test file): `Options{StatsTimeout: 50ms}` with a fake docker that sleeps 2 s; `ContainerCPU` returns an error. This covers the injected timeout. A default-value check on `New` is also fine.
- Command: `make lint test`.

### Risk
Low. Test-only changes plus one unexported-behaviour-neutral option on `local.Options` with the default unchanged (5 s). No protected paths, migrations, or concurrency changes.

### Size
S. Files: internal/executor/local/local.go, internal/executor/local/docker.go, internal/servecmd/hostcpu_test.go, internal/setupcmd/createapp_test.go, internal/ui/keys_test.go (plus an optional local executor test).

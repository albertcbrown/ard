---
role: engineer
status: done
attempt: 1
---
Removes 5 s deadlines that made tests flaky under load: the exec'd-script polls now wait 30 s, and the docker stats timeout is injectable so the executor test no longer depends on the production 5 s.

## Changes
- internal/executor/local/local.go, docker.go: new `Options.StatsTimeout` (default 5 s, so production is unchanged), used by `ContainerCPU`.
- internal/servecmd/hostcpu_test.go: the test wiring sets `StatsTimeout` to 30 s.
- internal/setupcmd/createapp_test.go (TestOpenBrowser) and internal/ui/keys_test.go: opener marker poll deadline raised from 5 s to 30 s.

## Testing
Ran `go test -count=1` on internal/setupcmd, servecmd, ui and executor/local; all pass. Did not run the full `make lint test` or the `-count=3` run, and added no new test for the injected timeout.

## Open issues
- The optional executor test for the injected timeout was not added.
- The in-process polls in reviewer/run_test.go and agentjob/job_test.go were left alone, as the plan allows.

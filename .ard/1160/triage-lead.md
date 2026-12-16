---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reported three low-severity coverage gaps in the local executor package: ExecGit, HostReach and Local.dockerKill. The fix is to add tests in that one package with no change to behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan tests that call ExecGit and HostReach by name and that run Local.dockerKill without a real Docker daemon, plus the test command to run.
- worker engineer: add the tests in internal/executor/local.

## Open issues
- Issue #1161 covers the same package but reports different findings (Local.dockerRunning and bytesReader in docker.go). It is not a duplicate. Both plans may add tests near docker.go, so the two pull requests could conflict. Doing them in sequence, or combining the test files, would avoid that.

---
role: engineer
status: done
attempt: 1
---
Adds a kimi agent adapter (Docker-only, env turn cap, no cost or token reporting) with per-adapter model credentials, as the plan describes. This round addresses the review findings: tests for the positive Docker-only paths, a Load-driven config test, and early rejection of kimi roles on k8s.

## Changes
- `internal/agent/kimi/`, `internal/agent/agent.go`, `internal/modelauth`, `internal/agentjob`, `internal/servecmd`, role loops, executors, `internal/config`, `internal/configcmd`, docs: the original change (unchanged this round except below).
- `internal/config/types.go`: `HostForbiddenErr` also rejects Docker-only roles on executor k8s, since the Secret forwarding list lacks the kimi credential.
- `internal/servecmd/cfgloader.go`: `src` is now a small `Load` interface so tests can fake it.
- `docs/proposal.md`: k8s sentence updated.
- Tests: new `internal/worker/execjob_test.go`, plus cases in `agentjob/command_test.go`, `executor/local/local_test.go`, `servecmd/cfgloader_test.go` and `config/load_test.go`.

## Testing
Ran `go test` for config, worker, agentjob, servecmd, configcmd and executor packages: all pass. gofmt clean on changed files.

## Review findings
- agentjob/command_test.go:796 (blocking): fixed: added a Docker-only adapter case for `ExecJob`, a worker `execJob` test, and a `Prepare` with agent image case (`local_test.go`).
- servecmd/cfgloader_test.go:1382: fixed: the test now calls `cfgLoader.Load` with a fake source (local, with image, k8s).
- servecmd/serve.go:684: fixed: kimi roles on k8s fail the config check and `Load` early; test added in config and servecmd.
- engine_agent.go:204 (low): not changed: harmless until an adapter sets `LimitHit`; out of scope.
- kimi/testdata/CAPTURE.md (info): not changed: fixtures stay synthetic until a real capture exists.

## Open issues
- `make lint` was not run; the reviewer reported a pre-existing parse error in `internal/roles/testdata/docs/skips/src/_x.go`, untouched here.

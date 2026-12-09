---
role: engineer
status: done
attempt: 1
---
Adds a Docker-only kimi agent adapter and makes model credentials per adapter, so a role can run on kimi and each job receives only its own adapter's credential.

## Changes
- `internal/agent/kimi/` (new): adapter (`kimi --output-format stream-json [--model] -p <msg>`, `KIMI_LOOP_MAX_STEPS_PER_TURN`, `KIMI_CODE_HOME`, `KIMI_API_KEY`, `DockerOnly()`), prompt text, stream parser (no turns, cost, usage or limit), synthetic fixtures with `CAPTURE.md`. Flags and variable names were read from the kimi 2.9.1 package, checked against the sha512 in the Dockerfile; nothing fetched is committed.
- `internal/agent/agent.go`: `DockerOnly` helper and `Registry.DockerOnlyNames`.
- `internal/modelauth`: `Set` (credential per adapter: `For`, `Require`, `Empty`, `AddTo`); generic `Require` message.
- `internal/agentjob`: `AgentCommand` and `ScannerCommand` take a `Set` and use the role's own adapter's credential, failing with `ErrInvalidSpec` when absent; `ExecJob` takes the registry and sets `RequireContainer`.
- Triage, reviewer, worker, scanner and servecmd: `Model`/`Creds` are a `Set`; `servecmd/agents.go` builds the registry (claude, kimi) and resolves one credential per adapter.
- Docker-only enforcement: `config.HostForbidden`/`HostForbiddenErr`, used by `ard config check` and the serve config loader; `executor.Job.RequireContainer` and `ErrContainerRequired`, refused in the local executor's `Prepare`. The local executor allows `KIMI_API_KEY`, `KIMI_CODE_HOME` and `KIMI_LOOP_MAX_STEPS_PER_TURN`.
- Docs: kimi paragraph in `docs/proposal.md`, entry in `docs/layout.md`.

## Testing
`go vet ./...`, `gofmt -l` and `go test ./...` all pass. New tests: kimi adapter and parser (argv, max-turns env, invalid specs, credential, Docker-only, success, error, no result, malformed and overlong lines, truncation, limit phrase sets no `LimitHit`); registry Docker-only; `modelauth.Set`; agentjob per-adapter credential and `RequireContainer`; `config.HostForbidden`; `ard config check` rejecting a kimi role without an image; local `Prepare` with `RequireContainer`; serve credential resolution (a claude-only environment logs nothing about kimi). Existing tests were updated for the `Set` and `ExecJob` signatures.

## Open issues
- The serve config is read per tick from git, so credentials are resolved at startup for every shipped adapter, not only those configured roles use. An unset kimi credential is logged only at DEBUG. A kimi role without a credential fails at job time with a clear error.
- Kubernetes: kimi's credential is not forwarded. The chart's admission policy under `deploy/` lists the allowed names, `TestChartTemplatesMatchContract` pins `jobpod.ModelEnv` to it, and `deploy/` is protected. A kimi job on k8s fails closed until a human PR updates the chart and `jobpod.ModelEnv`.
- The role prompt is passed by path in the message, because kimi 2.9.1 has no system-prompt-file flag.
- The fixtures are hand-written from the 2.9.1 source (`synthetic_*`); a real capture is still to follow (#620).
- `docs/TODO.md` is unchanged; the #56 line is left for the merge.

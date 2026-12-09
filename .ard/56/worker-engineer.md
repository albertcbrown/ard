---
role: engineer
status: done
attempt: 1
---
Adds a Docker-only kimi agent adapter and makes model credentials per adapter, so a role can run on kimi and each job receives only its own adapter's credential. This redoes the earlier attempt, which the diff guard held; the new test values are short and obviously synthetic.

## Changes
- `internal/agent/kimi/` (new): adapter (`kimi --output-format stream-json [--model] -p <msg>`, `KIMI_LOOP_MAX_STEPS_PER_TURN`, `KIMI_CODE_HOME`, `KIMI_API_KEY`, `DockerOnly()`), prompt text, stream parser (no turns, cost, usage or limit), `synthetic_*` fixtures and `CAPTURE.md`. Flags and variables were read from the kimi 2.9.1 package; nothing fetched is committed.
- `internal/agent/agent.go`: `DockerOnly`, `Registry.DockerOnlyNames`, `Registry.Names`.
- `internal/modelauth`: `Set` (per-adapter credentials: `For`, `Require`, `Empty`, `AddTo`); generic `Require` message.
- `internal/agentjob`: `AgentCommand`/`ScannerCommand` take a `Set` and use the role's own adapter's credential (`ErrInvalidSpec` when absent); `ExecJob` takes a Docker-only predicate and sets `RequireContainer`.
- Triage, reviewer, worker, scanner and servecmd: `Model`/`Creds` are a `Set`; `servecmd/agents.go` builds the registry (claude, kimi) and resolves one credential per adapter.
- Docker-only: `config.HostForbidden`/`HostForbiddenErr` used by `ard config check` and the serve config loader; `executor.Job.RequireContainer` and `ErrContainerRequired`, refused in the local executor's `Prepare`. Local executor allows the kimi variables.
- Docs: kimi paragraph in `docs/proposal.md`, entry in `docs/layout.md`.

## Testing
`go vet ./...`, `gofmt -l` and `go test ./...` pass. New tests: kimi adapter and parser (argv, turn env, invalid specs, credential, Docker-only, success/error/no result/malformed/overlong/truncation, limit phrase sets no `LimitHit`), registry Docker-only, `modelauth.Set`, agentjob per-adapter credential and `RequireContainer`, `config.HostForbidden`, `ard config check` rejecting a kimi role without an image, local `Prepare` with `RequireContainer`, serve credential resolution and loader rejection. Existing tests updated for the `Set` and `ExecJob` signatures.

## Open issues
- Kubernetes: kimi's credential is not forwarded. The chart's admission policy under `deploy/` lists allowed names and `jobpod.ModelEnv` is pinned to it; `deploy/` is protected, so a kimi job on k8s fails closed until a human PR updates both.
- Credentials are resolved at startup for every shipped adapter, not only those configured roles use; an unset kimi credential logs only at DEBUG. A kimi role without one fails at job time with a clear error.
- The role prompt is passed by path in the message, because kimi 2.9.1 has no system-prompt-file flag.
- Fixtures are hand-written from the 2.9.1 source; a real capture follows (#620). The local executor's Docker path for kimi is not run here (no Docker).
- `docs/TODO.md` is unchanged.

---
role: engineer
status: done
attempt: 1
---
Adds a kimi agent adapter (Docker-only, env turn cap, no cost or token data) and makes model credentials per adapter, so a role can run on kimi and each job receives only its own adapter's credential. dsh-tui stays out of scope.

## Changes
- `internal/agent/kimi/` (new): adapter (`kimi -p <message> --output-format stream-json [--model]`, `KIMI_LOOP_MAX_STEPS_PER_TURN`, `KIMI_CODE_HOME`, credential `KIMI_API_KEY`, `DockerOnly`), prompt text, stream parser, synthetic fixtures with a `CAPTURE.md`. Flags and variable names were read from the registry tarball of 2.9.1 after its sha512 matched the pin in `deploy/agent/Dockerfile`; nothing fetched is committed.
- `internal/agent/agent.go`: `DockerOnly(Adapter)` and `Registry.DockerOnlyNames()`.
- `internal/modelauth`: `Set` (adapter to credential) with `For`, `Require`, `RequireAny`, `AddTo`; generic `Require` message.
- `internal/agentjob`: `AgentCommand` and `ScannerCommand` take a `Set` and use the role's adapter's credential; `ExecJob` takes the registry and sets `RequireContainer`.
- Loops, `servecmd`, scanner engine: `Model` and `Creds` are now a `Set`; `newAgentRegistry()` registers claude and kimi; `resolveModelCredentials` resolves one credential per adapter (kimi's absence is silent).
- Docker-only enforcement: `config.HostForbidden`/`HostForbiddenErr`, used by `ard config check` and the serve config loader; `Job.RequireContainer` and `executor.ErrContainerRequired` in the local executor's `Prepare`.
- Executor allow lists (local defaults, k8s policy and config-dir check): kimi's fixed names and `KIMI_API_KEY` (local only).
- Docs: `docs/proposal.md` kimi paragraph, `docs/layout.md`.

## Testing
`go vet ./...` and `go test ./...` pass. `gofmt -l .` only flags the existing `internal/roles/testdata/docs/skips/src/_x.go`, which is untouched. Added tests: kimi adapter and parser (four fixtures, overlong and malformed lines, truncation, limit phrase sets no `LimitHit`), registry Docker-only, `modelauth.Set`, per-adapter credential in `agentjob`, `HostForbidden`, `config check` with a kimi role, serve credential resolution (claude-only logs nothing about kimi), `Prepare` with `RequireContainer`. Existing harnesses were moved to `modelauth.Set`.

## Open issues
- Kubernetes: `KIMI_API_KEY` is not in `jobpod.ModelEnv` or the k8s `AllowEnv`, because the chart under `deploy/` pins that list and I may not edit `deploy/`. A kimi role on `executor: k8s` fails closed until the chart and list are extended together; the proposal says so.
- The fixtures are synthetic; a real scrubbed capture should replace them. The stream shape was read from the package source, not a live run.
- kimi has no system-prompt flag, so the message tells the agent to read `prompt.txt`; the prompt is not injected as a system prompt.
- Serve resolves credentials for all registered adapters, not only those used by configured roles (config is not loaded yet at that point); the visible effect is the same, as an absent kimi key logs nothing.
- `docs/TODO.md` was left as is.

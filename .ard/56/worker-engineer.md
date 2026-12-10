---
role: engineer
status: done
attempt: 1
---
Adds a kimi agent adapter (`kimi -p ... --output-format stream-json`) and registers it, so a role can set `agent: kimi`. The adapter is Docker-only, bounds turns with an env var and reports no cost or tokens. Model credentials are now per adapter, so a job receives only its own adapter's credential. dsh-tui is out of scope.

## Changes
- `internal/agent/kimi/` (new): adapter, prompt, stream parser, synthetic fixtures and CAPTURE.md. Flags and variables were read from the registry tarball for 2.9.1, whose sha512 matched the Dockerfile pin. Nothing fetched is committed.
- `internal/agent/agent.go`: optional `DockerOnly` interface, `DockerOnlyNames`, `Names`.
- `internal/modelauth`: `Set` (adapter to credential), `For`, `Any`, `Require`, `AddTo`, `SetOf`.
- `internal/agentjob`: commands pick the role's own credential and fail with `ErrInvalidSpec` if there is none; `ExecJob` sets `RequireContainer`.
- `internal/executor`: `Job.RequireContainer`, `ErrContainerRequired`; local `Prepare` refuses a host run; kimi's two fixed env names and `KIMI_API_KEY` are allowed in the local executor.
- `internal/config`: `HostForbidden`, `HostForbiddenError`; used by `ard config check` and the serve config loader.
- `internal/servecmd`: `newAgentRegistry`, per-adapter credential resolution, the redactor gets every credential. Loops, scanner engine and the worker use `modelauth.Set`.
- Docs: proposal kimi paragraph, layout.

## Testing
`go vet ./...`, `gofmt -l` and `go test ./...` all pass. New tests cover the kimi command, env, parser (four fixtures, overlong lines, truncation, no limit from agent text), registry, `Set`, own-credential-only commands, `HostForbidden`, `Check` and local `Prepare`.

## Open issues
- Kubernetes: `KIMI_API_KEY` is not forwarded. `jobpod.ModelEnv` is pinned by a chart template under `deploy/`, which the plan says not to edit, so a kimi role on k8s fails. A human should update the chart, then `ModelEnv` and the k8s allow lists.
- The CLI has no system-prompt flag, so the message tells the agent to read the prompt file. Whether a headless run with an empty `KIMI_CODE_HOME` and only `KIMI_API_KEY` works, and whether tools are auto-approved, were not verified; no real capture exists.
- Config is not loaded in `buildDeps`, so credentials are resolved for every adapter; an unset kimi credential logs only at DEBUG, so claude-only setups show nothing.
- `HostForbidden` skips deterministic scanners (they run no agent); otherwise a default `agent: kimi` would reject them.
- No servecmd cfgloader test for the new rejection; `config` and `configcmd` tests cover it. `docs/TODO.md` is unchanged (no done convention there).

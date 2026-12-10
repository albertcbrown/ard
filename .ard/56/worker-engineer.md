---
role: engineer
status: done
attempt: 1
---
Adds a kimi agent adapter (Docker-only, turn cap through its environment, no cost or token data) and registers it, so a role can run on kimi through the existing agent key. Credentials are now resolved per adapter, and a kimi role that would run on the host is rejected by the config check, the serve config loader and the local executor.

## Changes
- `internal/agent/kimi/` (new): adapter (`kimi --prompt … --output-format stream-json`, `KIMI_API_KEY`, `KIMI_CODE_HOME`, `KIMI_LOOP_MAX_STEPS_PER_TURN`, `DockerOnly`), stream parser, prompt text, tests and `synthetic_*` fixtures with a CAPTURE.md.
- `internal/agent/agent.go`: `DockerOnly`, `Registry.DockerOnlyNames`, `Registry.Names`.
- `internal/modelauth`: `Set` (per-adapter credentials: `For`, `Require`, `RequireAny`, `IsZero`, `AddTo`); generic `Require` message.
- `internal/agentjob`: commands pick the role's own adapter credential (error wraps `ErrInvalidSpec` when absent); `ExecJob` sets `RequireContainer`.
- triage, reviewer, worker, scanner: `Model`/`Creds` are a `Set`; loop gates check that some role of the kind has a credential.
- `internal/servecmd`: `newAgentRegistry`, `resolveModelCredentials` (one credential per adapter), config loader check.
- `internal/executor`: `Job.RequireContainer`, `ErrContainerRequired`, enforced in local `Prepare`; local allow lists and config-dir check cover the kimi names.
- `internal/config`: `HostForbidden`, `CheckDockerOnly`; `internal/configcmd` `Check` uses it.
- Docs: `docs/proposal.md`, `docs/layout.md`.

## Testing
`make lint test`: all pass. New tests: kimi adapter and parser, registry Docker-only, `modelauth.Set`, agentjob credential isolation and `RequireContainer`, `HostForbidden`, `config check` with a kimi role, local `Prepare` without an image, serve credential resolution. Existing tests were updated for the `Set` type. Verified the npm 2.9.1 tarball against the Dockerfile's sha512 and read the flags, env names and stream-json writer from it; nothing fetched is committed.

## Open issues
- Kubernetes: the chart (`deploy/`, which I may not edit) pins the forwarded credential names, and `TestChartTemplatesMatchContract` ties `jobpod.ModelEnv` to it. So `KIMI_API_KEY` is not in `ModelEnv` or the k8s `AllowEnv`; a kimi job on k8s fails closed until a human updates the chart, then `ModelEnv` and the k8s policy lists.
- The CLI has no system-prompt flag (`--agent-file` needs frontmatter), so the message tells the agent to read the role's `prompt.txt`; its directory is passed with `--add-dir`.
- No permission flag is passed, as planned; the CLI's behaviour for tool approval in print mode was not exercised against a real run, nor was `KIMI_API_KEY` alone (no config.toml) confirmed to authenticate. Fixtures are hand-written from the CLI source, not recorded.
- The startup log for an unset non-claude credential is at debug level, since credentials are resolved before the config loads; loops warn when no role of a kind has one. A kimi role without a credential fails its job with `ErrInvalidSpec` rather than being skipped.
- `docs/TODO.md` has no done markers for this phase, so it is unchanged.

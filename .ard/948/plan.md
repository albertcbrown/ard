# Plan for #948

## Implementation

### Steps
All edits are to `docs/site/configuration.md`. No `mkdocs.yml` change: no new page is added. Verify each claim at the cited code before writing; where the audit is wrong, follow the code and say so in the PR description.

1. Intro duration paragraph: replace "`d` is not accepted, so write `720h`" with the true rule. `internal/config/duration.go` (`ParseDuration`, `durationToken`) accepts `ns us ms s m h d w`, compounds such as `1h30m`, and rejects bare numbers, zero, negatives and fractional `d`/`w`. Keep "No loop interval may be under `1m`" only if still true in `internal/config` (check the interval validation).
2. Global keys table: `tokens_per_day` row: remove "no cap is enforced yet". Check `internal/budget/tokens.go` (`Gate`, `TokenCapped`, `RoleTokensPerDay`) and where claims call it, then say a role at or over its daily cap gets no new claim. Keep the sentence on jobs that report no tokens. Also state the valid values for `executor` (`local` or `k8s`, `internal/config/defaults.go`) and `agent` (`claude`, `kimi`; confirm in the adapter registry, `internal/agent/`) in the existing rows.
3. Move the misplaced paragraph ("It applies to the command center, close-out and digest comments…") from the end of "## Keyboard" to the end of "## Display time zone", directly after the paragraph that ends "restart_required=true once."
4. Add a "## Environment variables" section with a table: `ARD_TIMEZONE` (display zone for one machine, first in the resolution order; `internal/servecmd/serve.go`, `internal/timefmt`), `ARD_AGENT_IMAGE` (default agent image; when set, no role runs on the host and roles without a Dockerfile run in Docker; unset means host mode for them; `internal/servecmd/serve.go` `EnvAgentImage`, `internal/servecmd/cfgloader.go`). Do not add other variables unless found in the code.
5. Overrides: add `when` for reviewers (`when.paths` globs and `when.triage` role names; at least one must be set; unknown triage role is an error; omitted means the reviewer runs on every PR; `internal/config/load.go` around the `when` handling). Add `network` (bool, any role; shown by `ard config check`; advisory, not enforced: `networkText` in `internal/config/render.go`). Update the `tests` row: `tests: ""` disables the test run (`internal/worker/run.go` checks `role.Tests != ""`). Confirm `agent` is listed as applicable to agents.
6. Intro paragraph: mention `ard config check --ref origin/main` (`internal/configcmd/config.go`, `loadRef`) as the way to check the config as `ard serve` reads it. Confirm the flag exists and its meaning.
7. Do NOT add a link to `keys.md` or mention `ard config keys`: they are not merged (#872 is open). Note in the PR that the Keyboard link is deferred.

### Network inputs
None.

### Test plan
- Docs-only. Run `mkdocs build --strict` if mkdocs is installed (see `docs/site/requirements.txt`); otherwise check relative links by hand.
- Check each changed statement against the cited file. `make test` and `make lint` should be unaffected; run `make test` once to confirm.
- Edge cases: the table rows stay valid Markdown (pipes escaped); the moved paragraph reads correctly under Display time zone.

### Risk
Low. Docs only, no protected path from `merge.protected_paths` is touched. Merge conflicts are likely with #907, #872 and #943, which also edit `docs/site/configuration.md`; the worker should keep edits narrow and rebase.

### Size
S to M (about 40 to 80 changed lines). Files: `docs/site/configuration.md`.

# Plan for #948

## Implementation

### Steps
All edits are to `docs/site/configuration.md` (refreshed against main at 4af4684). No `mkdocs.yml` change: no new page. Verify each claim at the cited code before writing; where the audit is wrong, follow the code and say so in the PR description. Keep the existing house style (short tables, operator wording).

1. Intro duration paragraph: replace "`d` is not accepted, so write `720h` for 30 days" with the true rule. `internal/config/duration.go` `ParseDuration` accepts `ns us ms s m h d w`, compounds such as `1h30m`, and rejects bare numbers, zero, negatives, fractional `d`/`w` and anything under one second. Keep "No loop interval may be under `1m`" only after checking the interval validation in `internal/config`.
2. `tokens_per_day` row: remove "no cap is enforced yet". Enforcement: `internal/budget/tokens.go` `tokenBlocked` (claim rule: refuse when used >= cap, or the room left is less than the role's largest recorded job, `min(worst, cap)`; running jobs reserve nothing; clears at local midnight in the display zone). Keep the sentence on jobs that report no tokens (confirm it is still true). The per-role override is already named in Overrides.
3. `executor` row: say `local` or `k8s` (`internal/config/defaults.go`, error "must be local or k8s"). `agent` row: say `claude` or `kimi` (`internal/agent/claude`, `internal/agent/kimi`, registry in `internal/agent/agent.go`; check how an unknown name fails). Note from `internal/config/types.go` around line 353 that an agent that runs only in a container needs a role Dockerfile or `ARD_AGENT_IMAGE`; confirm which agent that applies to before writing it.
4. Move the paragraph "It applies to the command center, close-out and digest comments…" from the end of "## Keyboard" (after the last table row, `log` / `scroll_page_down`) to the end of "## Display time zone", directly after the paragraph ending "restart_required=true once." Leave the Keyboard section otherwise as it is. `ard config keys` is already documented on main, so the earlier "leave it out" instruction no longer applies; do not touch that text.
5. Keyboard link to `keys.md`: no `docs/site/keys.md` exists on main (`grep keys.md docs` finds nothing), and the keys table is already inline on this page. Add no link and say so in the PR.
6. New "## Environment variables" section after "Display time zone" with a table: `ARD_TIMEZONE` (display zone for one machine; wins over `display.timezone`; `internal/servecmd/serve.go`), `ARD_AGENT_IMAGE` (default agent image; when set, no role runs on the host and a role without a Dockerfile runs in this image; unset means such roles run as a host subprocess; `internal/servecmd/cfgloader.go`, `internal/executor/local/local.go`, `internal/configcmd/config.go`). Re-grep `os.Getenv("ARD_` and add only variables operators set. Link back from the time zone paragraph.
7. Overrides section, add rows and edit existing ones: `when` (reviewers: `when.paths` globs, an entry ending in `/` is a directory, others are doublestar globs anchored at the repo root; `when.triage` triage role names; the reviewer runs when any path matches or any listed triage role ran; at least one of the two must be set; unknown triage role is an error; no `when` means every PR; `internal/config/load.go` `parseWhen` and `internal/config/types.go` `When.Matches`). `network` (bool, any role; `ard config check` shows it; advisory, not enforced: `networkText` in `internal/config/render.go`, which prints `false (advisory)`; confirm in `internal/config/load.go` the allowed kinds at the `"network": true` entry). `tests`: add that `tests: ""` runs no tests (`internal/worker/run.go` `jb.role.Tests != ""`). Update the intro sentence listing overrides any role may set to include `network`, and the `agent` applicability.
8. Intro paragraph: add `ard config check --ref origin/main` as the way to validate the config as `ard serve` reads it (`internal/configcmd/config.go` `loadRef`; it exports the ref's config files and checks them; an unresolvable ref is an error). Confirm the flag help text and wording.

### Network inputs
None.

### Test plan
- Docs only. Run `mkdocs build --strict` if mkdocs is installed (`docs/site/requirements.txt`); otherwise check relative links by hand.
- Check each changed statement against the cited file; list in the PR any audit item that was wrong or already fixed (the keys-page link, `ard config keys`).
- Edge cases: tables stay valid Markdown (pipes escaped); the moved paragraph reads correctly under Display time zone and nothing is left dangling under Keyboard.
- `make test` is unaffected; run once to confirm.

### Risk
Low. Docs only; no path from `merge.protected_paths` is touched. Other open docs issues (#963 among them) also edit this page, so keep edits narrow and rebase.

### Size
S to M (about 40 to 80 changed lines). Files: `docs/site/configuration.md`.

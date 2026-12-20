# Plan for #1263

## Implementation

### Steps

1. Edit `docs/site/install.md` requirements (lines 3-7): add `gh` as optional (needed for the command center approve key, `internal/effects/approve.go`, and as the token fallback, `internal/github/ghcli.go`; see `getting-started.md`). Add `gitleaks` as optional, only when `redact.gitleaks.enabled` is set (link `configuration.md#redaction`). Add `jq` (and `yq` only if a script scanner under `internal/roles/scanners/` needs it; the worker greps to confirm) as host tools for the roles that run as host subprocesses without Docker. Say when each is needed.
2. In the same file, move the "## Build from source" section (lines 24-33) above "## Homebrew". Keep its commands, then add a sentence that `./bin/ard version` should print the version.
3. Retitle the Homebrew section "## Homebrew (not available yet, #177)". Add a lead sentence: no release carries archives yet and the tap does not exist, so these commands fail today. Say the attestation check applies once releases carry archives.
4. Replace "see the Guardrails section of the proposal" with a link, as `docs/site/index.md:62` does: `[Guardrails section of the design proposal](https://github.com/albertcbrown/ard/blob/main/docs/proposal.md#guardrails)` (heading is at `docs/proposal.md:564`).
5. Run `make docs-check` (needs mkdocs; if it is absent, run `go test ./internal/docscheck/...` and say so).

### Network inputs
None.

### Test plan
- `make docs-check` passes: mkdocs strict build (no broken links) and `go test ./internal/docscheck/...`.
- Manual: the Build from source section is first; requirements list `gh` and `gitleaks` with when each is needed; the Homebrew section is marked not available (#177); the Guardrails link resolves.
- Failure case: a wrong relative link such as `configuration.md#redaction` fails the strict build.

### Risk
Low. Docs only; no code, no protected paths, no public interfaces. Issue #1261 edits nearby pages (not install.md); a small rebase is possible.

### Size
S. Files touched: `docs/site/install.md`.

# Install

ard runs on macOS and Linux. It needs:

- Go (to build), `make` and `git` 2.47.0 or newer. An older git fails some fetches.
- The `claude` CLI for the default agent.
- Docker, only for roles that ship a `Dockerfile` (the cve, docs, error-codes, lint, lts, missing-tests, trufflehog and trufflehog-history scanners, and the security-review reviewer). The other starter roles run as host subprocesses. See [Roles](roles/index.md).
- Optional: the `gh` CLI. It is needed for the command center's approve key and as the fallback source for a GitHub token. See [Getting started](getting-started.md).
- Optional: `gitleaks`, only when `redact.gitleaks.enabled` is set. See [Redaction](configuration.md#redaction).
- Optional: `jq`, for roles that run as host subprocesses without Docker and call it.

## Build from source

```sh
git clone https://github.com/albertcbrown/ard
cd ard
make build
./bin/ard version
```

Put `bin/ard` on your `PATH`.

`./bin/ard version` should print the version.

## Homebrew (not available yet, #177)

No release carries archives yet and the tap does not exist, so these commands fail today. The attestation check applies once releases carry archives.

```sh
brew install --cask albertcbrown/tap/ard
ard version
```

Upgrade with `brew upgrade --cask albertcbrown/tap/ard`. `brew uninstall --cask ard` removes the binary and leaves `~/.ard/` alone. The binary is not yet signed or notarized, so the cask clears the macOS quarantine flag after install (the cask's `postflight_steps`); see the [Guardrails section of the design proposal](https://github.com/albertcbrown/ard/blob/main/docs/proposal.md#guardrails).

To check a downloaded release archive was built by ard's release workflow, verify its build provenance:

```sh
gh attestation verify ard_<version>_<os>_<arch>.tar.gz -R albertcbrown/ard
```

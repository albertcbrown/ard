# Install

ard runs on macOS and Linux. It needs:

- Go (to build), `make` and `git` 2.47.0 or newer. An older git fails some fetches.
- The `claude` CLI for the default agent.
- Docker, only for roles that ship a `Dockerfile` (the cve, docs, error-codes, lint, lts, missing-tests, trufflehog and trufflehog-history scanners, and the security-review reviewer). The other starter roles run as host subprocesses. See [Roles](roles/index.md).

## Homebrew

```sh
brew install --cask albertcbrown/tap/ard
ard version
```

Upgrade with `brew upgrade --cask albertcbrown/tap/ard`. `brew uninstall --cask ard` removes the binary and leaves `~/.ard/` alone. The binary is not yet signed or notarized, so the cask clears the macOS quarantine flag after install (the cask's `postflight_steps`); see the Guardrails section of the proposal.

To check a downloaded release archive was built by ard's release workflow, verify its build provenance:

```sh
gh attestation verify ard_<version>_<os>_<arch>.tar.gz -R albertcbrown/ard
```

## Build from source

```sh
git clone https://github.com/albertcbrown/ard
cd ard
make build
./bin/ard version
```

Put `bin/ard` on your `PATH`.
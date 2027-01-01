# Install

ard runs on macOS and Linux. It needs:

- Go (to build), `make` and `git` 2.47.0 or newer. An older git fails some fetches.
- The `claude` CLI for the default agent.
- Docker, only for roles that ship a `Dockerfile` (the cve, docs, error-codes, lint, lts, missing-tests, trufflehog and trufflehog-history scanners, and the security-review reviewer, which also needs `ARD_AGENT_IMAGE` on the `local` executor). The other starter roles run as host subprocesses. See [Roles](roles/index.md).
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

## From a GitHub release

Each release is tagged `v<version>` on the [releases page](https://github.com/albertcbrown/ard/releases). `gh release list -R albertcbrown/ard` lists them, newest first.

### Prebuilt archive

Each release from the first one after #1419 has one `tar.gz` per platform (earlier releases have no files and can't get them, because published releases are immutable), named `ard_<version>_<os>_<arch>.tar.gz` (`<version>` without the leading `v`; `<os>` is `darwin` or `linux`, `<arch>` is `arm64` or `amd64`), plus `checksums.txt`.

```sh
VERSION=0.1.618 OS=darwin ARCH=arm64   # pick your release and platform
gh release download "v$VERSION" -R albertcbrown/ard \
  -p "ard_${VERSION}_${OS}_${ARCH}.tar.gz" -p checksums.txt
shasum -a 256 --ignore-missing -c checksums.txt   # Linux: sha256sum --ignore-missing -c checksums.txt
gh attestation verify "ard_${VERSION}_${OS}_${ARCH}.tar.gz" -R albertcbrown/ard
tar -xzf "ard_${VERSION}_${OS}_${ARCH}.tar.gz" ard
sudo install -m 0755 ard /usr/local/bin/ard        # or any directory on your PATH
ard version
```

On macOS the binary isn't signed or notarized yet, so Gatekeeper blocks a downloaded copy. Clear the quarantine flag after checking the attestation: `xattr -d com.apple.quarantine /usr/local/bin/ard`.

To upgrade, repeat with the new version. `~/.ard/` is left as it is.

### Build a release from source (works today)

Build the tagged source with the same flags as the release:

```sh
VERSION=v0.1.618
git clone --depth 1 --branch "$VERSION" https://github.com/albertcbrown/ard
cd ard
make build VERSION="$VERSION"
./bin/ard version
```

Or, with Go installed, skip the clone:

```sh
VERSION=v0.1.618
CGO_ENABLED=0 go install -trimpath -ldflags "-s -w -X main.version=$VERSION" \
  github.com/albertcbrown/ard/cmd/ard@"$VERSION"
ard version
```

`go install` puts `ard` in `$(go env GOPATH)/bin`, which must be on your `PATH`. Without the `-ldflags`, `ard version` can't report the release version.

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

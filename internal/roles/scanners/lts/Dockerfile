# Pinned tool image for the lts scanner. Versions verified 2026-11-23:
#   jq 1.8.2 (same checksums as scanners/cve), yq v4.54.3 (mikefarah/yq,
#   published 2026-11-09). The yq checksums come from the release's own
#   checksums file; see internal/roles/testdata/lts/CAPTURE.md.
# The base image is the same pinned golang image as scanners/cve/Dockerfile, so
# layers are shared and curl, ca-certificates and sh are already there. It is
# pinned by multi-arch index digest; Docker ignores the tag when a digest is
# present; it is there for readers.
#
# `go` comes from the base image; the scanner uses it only for `go list -u -m`
# (outdated direct Go modules), with its own GOFLAGS and caches in its temp dir.
# The Python check adds no tool: yq reads pyproject.toml, Pipfile and the TOML
# lockfiles, and curl asks pypi.org; no pip or Python is installed.
#
# JavaScript / TypeScript: Node.js v26.13.1 (LTS, brings npm; checksums from
# nodejs.org's SHASUMS256.txt), pnpm v12.24.0 (release tarball, checksums from
# the digests GitHub shows for the assets) and yarn classic v1.22.22 (tarball;
# yarn publishes no checksum file, see CAPTURE.md). bun is not installed: the
# scanner skips bun projects. corepack is not used.
# The Ruby check needs no new tool: it parses Gemfile.lock as text with jq and asks
# rubygems.org with curl. There is no bundle or ruby here, so no Gemfile is evaluated.
# The Rust check adds no tool either: yq reads Cargo.toml and Cargo.lock, and curl
# fetches the crates.io sparse index (https://index.crates.io/); no cargo is installed.
# The NuGet check adds no tool: yq reads project XML (*.csproj, Directory.Packages.props) and
# curl fetches https://api.nuget.org/v3-flatcontainer/; no dotnet or MSBuild is installed.
# The PHP check runs `composer outdated --locked` (Composer 2.11.3, the newest 2.x
# release more than two weeks old on 2026-12-13; checksum from getcomposer.org's own
# composer.phar.sha256sum). PHP comes from Debian's php-cli package (apt verifies
# it against the distro keyring); no extension beyond mbstring, curl and xml.
#
# The image does NOT copy `scan`: the executor mounts this role directory
# read-only, so the mounted script is always the one that runs.
# Run:  docker run --rm -v "$PWD":/repo:ro -v <role dir>:/role:ro -w /repo IMAGE /role/scan

ARG GO_IMAGE=golang:1.27.4-trixie@sha256:f18c3d73a184fb0582828510722e723b63a93f7188d11dd223d9be6f6880e65d

FROM ${GO_IMAGE} AS tools
ARG TARGETARCH
# xz-utils unpacks Node's .tar.xz; the golang image does not ship it.
RUN apt-get update \
    && apt-get install -y --no-install-recommends xz-utils \
    && rm -rf /var/lib/apt/lists/*
ARG JQ_VERSION=1.8.2
ARG JQ_SHA256_AMD64=b1c22172dd303f3be49e935aa56aa48a8b7a46e0bc838b4997d3bb451495870f
ARG JQ_SHA256_ARM64=8b85c817833814ddca00a144c33705546355afccf0cf39b188f3cdb48b852309
ARG YQ_VERSION=v4.54.3
ARG YQ_SHA256_AMD64=129534601871538efe0ba4c5e62a34fb1d5f469bcb975c4fddeb467d82974973
ARG YQ_SHA256_ARM64=89f69310b61b68d1245065a1241d1fc843f7a36cd6103ffd77ad987613bd1b67
ARG NODE_VERSION=v26.13.1
ARG NODE_SHA256_AMD64=5c063e46bab0fbc1c17cc445d7ff129cbdcd0471be6ed83b6ab864f8143bc864
ARG NODE_SHA256_ARM64=89e1853138db51e8b82d3e98ba9c0d3f2956a28e5e55ea1b7e12d25aae92d5dd
ARG PNPM_VERSION=v12.24.0
ARG PNPM_SHA256_AMD64=1c67021e5203fb4c9cf11d9a4ade225417b299e6ef0316203e15b85cbe374585
ARG PNPM_SHA256_ARM64=25d9b8ba9f192fa645240f4070380db80ce69b329aebd2b10155683dbb3e10ff
ARG YARN_VERSION=v1.22.22
ARG YARN_SHA256=88268464199d1611fcf73ce9c0a6c4d44c7d5363682720d8506f6508addf36a0
ARG COMPOSER_VERSION=2.11.3
ARG COMPOSER_SHA256=04f8b003da4e3a2459056591fbfebd02b4dc3e5adeb158616b90cf55a65113ec
RUN set -eu; \
    case "${TARGETARCH}" in \
      amd64) jq_sha="${JQ_SHA256_AMD64}"; yq_sha="${YQ_SHA256_AMD64}"; node_sha="${NODE_SHA256_AMD64}"; pnpm_sha="${PNPM_SHA256_AMD64}"; node_arch=x64 ;; \
      arm64) jq_sha="${JQ_SHA256_ARM64}"; yq_sha="${YQ_SHA256_ARM64}"; node_sha="${NODE_SHA256_ARM64}"; pnpm_sha="${PNPM_SHA256_ARM64}"; node_arch=arm64 ;; \
      *) echo "unsupported arch: ${TARGETARCH}" >&2; exit 1 ;; \
    esac; \
    mkdir /out; \
    curl -fsSL -o /out/jq "https://github.com/jqlang/jq/releases/download/jq-${JQ_VERSION}/jq-linux-${TARGETARCH}"; \
    echo "${jq_sha}  /out/jq" | sha256sum -c -; \
    curl -fsSL -o /out/yq "https://github.com/mikefarah/yq/releases/download/${YQ_VERSION}/yq_linux_${TARGETARCH}"; \
    echo "${yq_sha}  /out/yq" | sha256sum -c -; \
    chmod 0755 /out/jq /out/yq; \
    mkdir -p /out/node /out/pnpm /out/yarn; \
    curl -fsSL -o /tmp/node.tar.xz "https://nodejs.org/dist/${NODE_VERSION}/node-${NODE_VERSION}-linux-${node_arch}.tar.xz"; \
    echo "${node_sha}  /tmp/node.tar.xz" | sha256sum -c -; \
    tar -xJf /tmp/node.tar.xz -C /out/node --strip-components=1; \
    curl -fsSL -o /tmp/pnpm.tar.gz "https://github.com/pnpm/pnpm/releases/download/${PNPM_VERSION}/pnpm-linux-${node_arch}.tar.gz"; \
    echo "${pnpm_sha}  /tmp/pnpm.tar.gz" | sha256sum -c -; \
    tar -xzf /tmp/pnpm.tar.gz -C /out/pnpm; \
    curl -fsSL -o /tmp/yarn.tar.gz "https://github.com/yarnpkg/yarn/releases/download/${YARN_VERSION}/yarn-${YARN_VERSION}.tar.gz"; \
    echo "${YARN_SHA256}  /tmp/yarn.tar.gz" | sha256sum -c -; \
    tar -xzf /tmp/yarn.tar.gz -C /out/yarn --strip-components=1; \
    curl -fsSL -o /out/composer.phar "https://getcomposer.org/download/${COMPOSER_VERSION}/composer.phar"; \
    echo "${COMPOSER_SHA256}  /out/composer.phar" | sha256sum -c -; \
    chmod 0755 /out/composer.phar

FROM ${GO_IMAGE}
COPY --from=tools /out/jq /usr/local/bin/jq
COPY --from=tools /out/yq /usr/local/bin/yq
COPY --from=tools /out/node /opt/node
COPY --from=tools /out/pnpm /opt/pnpm
COPY --from=tools /out/yarn /opt/yarn
COPY --from=tools /out/composer.phar /usr/local/bin/composer
RUN apt-get update \
    && apt-get install -y --no-install-recommends php-cli php-mbstring php-curl php-xml unzip \
    && rm -rf /var/lib/apt/lists/*
RUN ln -s /opt/node/bin/node /usr/local/bin/node \
    && ln -s /opt/node/bin/npm /usr/local/bin/npm \
    && ln -s /opt/pnpm/pnpm /usr/local/bin/pnpm \
    && ln -s /opt/yarn/bin/yarn /usr/local/bin/yarn
ENV TMPDIR=/var/tmp

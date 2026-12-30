# Pinned tool image for the error-codes scanner. jq 1.8.2, verified 2026-11-21
# against the project's published checksums. The base image is the same
# multi-arch index digest as scanners/cve/Dockerfile (golang:1.27.5-trixie,
# verified 2026-11-23 with `docker buildx imagetools inspect`), so its layers
# are shared; a test keeps both in step. No Go tools are installed.
#
# The image does NOT copy `scan` or `errcodes.jq`: the executor mounts this role
# directory read-only, so the mounted script is always the one that runs.
# Run:  docker run --rm -v "$PWD":/repo:ro -v <role dir>:/role:ro -w /repo IMAGE /role/scan

ARG GO_IMAGE=golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50

FROM ${GO_IMAGE} AS tools
ARG TARGETARCH
ARG JQ_VERSION=1.8.2
ARG JQ_SHA256_AMD64=b1c22172dd303f3be49e935aa56aa48a8b7a46e0bc838b4997d3bb451495870f
ARG JQ_SHA256_ARM64=8b85c817833814ddca00a144c33705546355afccf0cf39b188f3cdb48b852309
RUN set -eu; \
    case "${TARGETARCH}" in \
      amd64) jq_sha="${JQ_SHA256_AMD64}" ;; \
      arm64) jq_sha="${JQ_SHA256_ARM64}" ;; \
      *) echo "unsupported arch: ${TARGETARCH}" >&2; exit 1 ;; \
    esac; \
    mkdir /out; \
    curl -fsSL -o /out/jq "https://github.com/jqlang/jq/releases/download/jq-${JQ_VERSION}/jq-linux-${TARGETARCH}"; \
    echo "${jq_sha}  /out/jq" | sha256sum -c -; \
    chmod 0755 /out/jq

FROM ${GO_IMAGE}
COPY --from=tools /out/jq /usr/local/bin/jq
# The scan only writes intermediate files under mktemp -d: it needs a writable,
# not executable, directory. Use the executor's --tmpfs /tmp; the root is
# read-only, so /var/tmp is not writable.

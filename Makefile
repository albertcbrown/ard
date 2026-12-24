VERSION ?= $(shell git describe --tags --match 'v[0-9]*.[0-9]*.[0-9]*' --exclude 'v*-*' --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: cve-integration build test test-race lint fmt clean cve-fixtures lts-fixtures lint-scanner-fixtures chart-test image-test agent-image agent-image-test kind-e2e docs-check release-check roles-build

build:
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o bin/ard ./cmd/ard

test:
	go test ./...

test-race:
	go test -race ./...

lint:
	go vet ./...
	@out="$$(find . -name '*.go' -not -path '*/testdata/*' -print0 | xargs -0 gofmt -l)"; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

fmt:
	find . -name '*.go' -not -path '*/testdata/*' -print0 | xargs -0 gofmt -w

# Renders the two Argo CD charts under deploy/ and checks them (needs helm and yq;
# run by the ard-ci pipeline, not part of `make test`).
chart-test:
	deploy/test-charts.sh

# Builds both published images (ard and ard-agent) for both platforms and checks
# them, including the no-secrets scan (needs Docker buildx, network, go and jq;
# not part of `make test`).
image-test:
	deploy/test-image.sh
	deploy/test-agent-image.sh ard-agent:dev

# Builds the default ard-agent image for this host as ard-agent:dev and prints its
# ID (for ARD_AGENT_IMAGE and role images built FROM it). The published image is
# built by ard-build. Needs Docker and network; not part of `make test`.
agent-image:
	docker build -t ard-agent:dev deploy/agent
	docker image inspect --format '{{.Id}}' ard-agent:dev

# Builds ard-agent for both platforms, loads this host's as ard-agent:dev and
# checks it (needs Docker buildx, network, go and jq; not part of `make test`).
agent-image-test:
	deploy/test-agent-image.sh ard-agent:dev

# Runs `docker build` (with the build cache) on every role directory that has a
# Dockerfile: internal/roles/** and this repo's .ard/<type>/<name>/. Skips when
# Docker is not available. Needs Docker and network; not part of `make test`.
roles-build:
	go test -tags dockerbuild -run TestDockerBuildRoles -count=1 -timeout 60m ./internal/roles/

# Real-tool cve scanner tests: vulnerable fixtures for every ecosystem, the
# excluded-path cases, and the same in the pinned image. Needs osv-scanner,
# govulncheck, go, jq and network; Docker tests skip without Docker. Not part
# of `make test`.
cve-integration:
	go test -tags integration ./internal/roles -run 'CVE|Integration' -count=1 -timeout 60m

# Regenerates the real cve scanner fixtures inside the pinned tool image.
# Needs Docker and network; not part of `make test`.
cve-fixtures:
	docker build -t ard-cve-fixtures internal/roles/scanners/cve
	docker run --rm --user "$$(id -u):$$(id -g)" -e HOME=/tmp \
	  -v "$$PWD/internal/roles:/roles" -w /roles ard-cve-fixtures sh testdata/cve/regen.sh

# Regenerates the real lts API fixtures inside the pinned lts image (see
# internal/roles/testdata/lts/regen.sh). Needs Docker and network; not part of `make test`.
lts-fixtures:
	docker build -t ard-lts-fixtures internal/roles/scanners/lts
	docker run --rm --user "$$(id -u):$$(id -g)" -e HOME=/tmp \
	  -v "$$PWD/internal/roles:/roles" -w /roles ard-lts-fixtures sh testdata/lts/regen.sh

# Regenerates the real lint scanner fixtures in the pinned image (see
# internal/roles/testdata/lint/regen.sh). Needs Docker; not part of `make test`.
lint-scanner-fixtures:
	docker build -t ard-lint-fixtures internal/roles/scanners/lint
	docker run --rm --user "$$(id -u):$$(id -g)" -e HOME=/tmp \
	  -v "$$PWD/internal/roles:/roles" -w /roles ard-lint-fixtures sh testdata/lint/regen.sh

# Builds the user docs site strictly (needs mkdocs-material: pip install -r
# docs/site/requirements.txt) and runs the docs drift test (part of `make test`).
docs-check:
	mkdocs build --strict -d /tmp/ard-site
	go test ./internal/docscheck/...

# Validates .goreleaser.yaml and builds a snapshot release of all four targets
# (needs goreleaser v2 and python3; not part of `make test`).
release-check:
	deploy/test-release.sh

clean:
	rm -rf bin

# End-to-end test of the Kubernetes executor on a kind cluster it creates (or
# ARD_KIND_CLUSTER). Needs Docker, kind (0.24 or later), kubectl, helm and network; about 4 CPU
# and 8 GiB; ~10 minutes. Not part of `make test`. ARD_KIND_KEEP=1 keeps the cluster.
kind-e2e:
	ARD_KIND_E2E=1 go test -tags integration -run TestKind ./internal/executor/kube/e2e/ -timeout 30m -v

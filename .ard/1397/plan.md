# Plan for #1397

## Implementation

### Steps
1. Look up the multi-arch index digest of `golang:1.27.5-trixie` with `docker buildx imagetools inspect golang:1.27.5-trixie` (or the registry API). This is the same procedure the Dockerfile comments describe. Never invent a digest.
2. Replace `golang:1.27.4-trixie@sha256:f18c3d73a184fb0582828510722e723b63a93f7188d11dd223d9be6f6880e65d` with `golang:1.27.5-trixie@sha256:<new index digest>` in every Dockerfile that has it. The scanner images (and the reason `Installed: 1.27.4` is reported) take the toolchain from these images:
   - `Dockerfile` (line 28, merge-protected)
   - `deploy/agent/Dockerfile` (line 55, merge-protected)
   - `internal/roles/reviewers/security-review/Dockerfile`
   - `internal/roles/scanners/{cve,docs,error-codes,lint,lts,missing-tests,trufflehog,trufflehog-history}/Dockerfile`
   Find them all with `grep -rn f18c3d73 . --exclude-dir=.git --exclude-dir=.ard`.
3. Update the `1.27.4` mentions in the comments of those Dockerfiles (cve, docs, error-codes, lint, missing-tests, trufflehog*) to `1.27.5`.
4. In `go.mod`, change `go 1.27` to `go 1.27.5`. The cve scanner measures stdlib findings against the toolchain selected from go.mod, and this makes a local `go` older than 1.27.5 fail loudly. Run `go mod tidy` and check that go.sum does not change.
5. Check `internal/roles/lts_test.go:142` and `internal/roles/cve_docker_integration_test.go:19`. Both use 1.27.4 as fixture or comment text. Leave fixtures that only describe scan output (`testdata/`, `lint_scan_test.go`) alone unless a test fails. Update the comment in the integration test if it now misleads.
6. Sibling issues #1398 to #1402 are also stdlib findings from the same scan. Check with `govulncheck ./...` (local Go is already 1.27.5) whether each is fixed in 1.27.5. If so, this one PR fixes all of them.

### Network inputs
None. No file is downloaded. Step 1 needs a registry lookup of an image digest. The worker role engineer has network: true, so the worker does it. The digest must come from the registry output, not from memory.

### Test plan
- `make lint test` (from CLAUDE.md and the Makefile). It must pass after the change.
- `go build ./...` and `go vet ./...` with go 1.27.5.
- `govulncheck ./...` reports no stdlib finding fixed in 1.27.5. Failure case: if one still reports, record which advisory and its fixed version.
- `grep -rn "1\.27\.4" . --exclude-dir=.git --exclude-dir=.ard` leaves only intentional fixture hits.
- Optional, with Docker: `docker build` of one scanner image to prove the new digest resolves. This is not part of `make test`.

### Risk
Low to medium. It is a patch-level toolchain bump with no API change. `Dockerfile` and `deploy/` are in merge.protected_paths, so the PR waits for human approval. The change touches build and release images. A wrong digest would break the image builds, so the digest must come from the registry.

### Size
S, about 30 changed lines. Files: go.mod, Dockerfile, deploy/agent/Dockerfile, internal/roles/reviewers/security-review/Dockerfile, the eight internal/roles/scanners/*/Dockerfile files listed in step 2, and possibly internal/roles/cve_docker_integration_test.go.

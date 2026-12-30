# Plan for #1402

## Implementation

### Steps
1. Check the default branch first. Issues #1397, #1398, #1400 and #1401 plan the same 1.27.4 to 1.27.5 toolchain bump. If one has merged, only verify (step 5) and report that the diff is empty.
2. Look up the multi-arch index digest of `golang:1.27.5-trixie` with `docker buildx imagetools inspect golang:1.27.5-trixie`. Never invent a digest.
3. Replace the pinned `golang:1.27.4-trixie@sha256:...` with `golang:1.27.5-trixie@sha256:<new digest>` in `Dockerfile`, `deploy/agent/Dockerfile`, `internal/roles/reviewers/security-review/Dockerfile` and the Dockerfiles under `internal/roles/scanners/` (lint, missing-tests, cve, docs, lts, trufflehog, error-codes, trufflehog-history). Find them with `grep -rln "1\.27\.4" . --exclude-dir=.git --exclude-dir=.ard`. Leave fixtures under `internal/roles/testdata/` alone. `internal/roles/scanners/cve/scan` only mentions 1.27.4 in a comment (line 58); leave it. Change a Go test (`lint_scan_test.go`, `cve_test.go`, `lts_test.go`, `cve_docker_integration_test.go`) only if it asserts the Dockerfile pin.
4. In `go.mod`, change `go 1.27` to `go 1.27.5`, then run `go mod tidy` and check that go.sum does not change. The workflows read the version from go.mod, so nothing under `.github/` needs an edit.
5. Run `govulncheck ./...` and confirm GO-2026-7049 (CVE-2026-97053) is no longer reported.

### Network inputs
None. No file is downloaded. Step 2 is a registry lookup that the worker role engineer (network: true) performs.

### Test plan
- `make lint test`: must pass.
- `go build ./...` and `go vet ./...`.
- `govulncheck ./...`: no net/http finding for GO-2026-7049. If it persists, record the advisory and its fixed version.
- `grep -rln "1\.27\.4" . --exclude-dir=.git --exclude-dir=.ard` leaves only fixtures, comments and tests that use it as sample data.
- Edge case: another bump already merged, so the diff is empty.
- Failure case: the digest lookup fails; stop and report rather than guess.

### Risk
Low. A patch-level toolchain bump with no API change. `Dockerfile` and `deploy/` are in merge.protected_paths, so the PR waits for human approval. A wrong digest would break image builds. Sibling issues #1397, #1398, #1400 and #1401 edit the same files, so run them one after another or merge them into one bump.

### Size
S, about 40 changed lines. Files: go.mod, Dockerfile, deploy/agent/Dockerfile, internal/roles/reviewers/security-review/Dockerfile, internal/roles/scanners/*/Dockerfile.

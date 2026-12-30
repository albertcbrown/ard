# Plan for #1400

## Implementation

### Steps
1. Check the default branch first. Issue #1397 plans the same 1.27.4 to 1.27.5 toolchain bump, so if it has merged, only verify and close out (step 5).
2. Otherwise, look up the multi-arch index digest of `golang:1.27.5-trixie` with `docker buildx imagetools inspect golang:1.27.5-trixie`. Never invent a digest.
3. Replace the pinned `golang:1.27.4-trixie@sha256:...` with `golang:1.27.5-trixie@sha256:<new digest>` in `Dockerfile` (merge-protected), `deploy/agent/Dockerfile` (merge-protected), `internal/roles/reviewers/security-review/Dockerfile` and the scanner Dockerfiles under `internal/roles/scanners/`. Find them with `grep -rn "1\.27\.4" . --exclude-dir=.git --exclude-dir=.ard`. Update comment mentions too.
4. In `go.mod`, change `go 1.27` to `go 1.27.5`, then run `go mod tidy` and check that go.sum does not change.
5. Run `govulncheck ./...` and confirm GO-2026-7039 (CVE-2026-97049) is no longer reported.

### Network inputs
None. No file is downloaded. Step 2 is a registry lookup that the worker role engineer (network: true) performs.

### Test plan
- `make lint test`: must pass.
- `go build ./...` and `go vet ./...`.
- `govulncheck ./...`: no mime/multipart finding. If it persists, record the advisory and its fixed version.
- `grep -rn "1\.27\.4" . --exclude-dir=.git --exclude-dir=.ard` leaves only fixture hits (`testdata/`, `internal/roles/lts_test.go`).
- Edge case: if #1397 already merged, the diff is empty and the worker reports that.

### Risk
Low. A patch-level toolchain bump with no API change, and the finding is unreachable. `Dockerfile` and `deploy/` are in merge.protected_paths, so the PR waits for human approval. A wrong digest would break image builds.

### Size
S, about 30 changed lines. Files: go.mod, Dockerfile, deploy/agent/Dockerfile, internal/roles/reviewers/security-review/Dockerfile, internal/roles/scanners/*/Dockerfile.

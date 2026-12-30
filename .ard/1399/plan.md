# Plan for #1399

## Implementation

### Steps
1. go.mod: add the line `toolchain go1.27.5` after `go 1.27`. CI reads the version from go.mod (`go-version-file`), so the fixed stdlib is used there too. Run `go mod tidy` and confirm it makes no other change.
2. Look up the multi-arch index digest of `golang:1.27.5-trixie` (see Network inputs). Do not guess it.
3. Replace `golang:1.27.4-trixie@sha256:f18c3d73a184fb0582828510722e723b63a93f7188d11dd223d9be6f6880e65d` with `golang:1.27.5-trixie@sha256:<new digest>` in every pin, found with `grep -rn "1\.27\.4" --exclude-dir=.git --exclude-dir=.ard .`:
   - Dockerfile (line 28), deploy/agent/Dockerfile (line 55, and the capture-date comment near line 35)
   - internal/roles/reviewers/security-review/Dockerfile
   - internal/roles/scanners/{cve,lint,lts,trufflehog,trufflehog-history,error-codes,missing-tests,docs}/Dockerfile, including the comments that name `golang:1.27.4-trixie` and the `imagetools inspect` commands.
4. Check the Go tests and deploy/test-agent-image.sh (line 69 derives the Go version from GO_IMAGE) for hard-coded 1.27.4 or the old digest. Update them only where they assert the pin. Leave the govulncheck fixtures under internal/roles/testdata/ alone; they are recorded scan output.
5. Run govulncheck (or `go version` plus `go vet`) to confirm GO-2026-7037 is no longer reported.

### Network inputs
None as repository files. The digest is looked up, not downloaded.
- Lookup: `docker buildx imagetools inspect golang:1.27.5-trixie` (or the Docker Hub registry manifest for golang:1.27.5-trixie), read the top-level index digest.
- Pinned version: Go 1.27.5 (the fixed release named in the issue).
- Verification: the digest must be the multi-arch index digest, the same kind as the existing pins. Cross-check against the official-images library file https://github.com/docker-library/official-images/blob/master/library/golang.
- Provider: worker (engineer role has network: true).

### Test plan
- Run `go build ./...` and `go test ./...`. Any test that asserts the Dockerfile pins should pass with the new digest in every file.
- Check that all Dockerfiles carry the identical digest: `grep -rhoE "golang:1\.27\.[0-9]+-trixie@sha256:[0-9a-f]+" --exclude-dir=.git --exclude-dir=.ard . | sort -u` gives exactly one line.
- Failure case: if 1.27.5 is not yet published as a trixie image, stop and report it.
- Run `govulncheck ./...` and expect no stdlib finding for GO-2026-7037.

### Risk
Low. This is a Go patch release with no API change. The change touches the build images, and CI toolchain selection through go.mod. No protected path is expected, but check merge.protected_paths in .ard/config.yaml for Dockerfile and go.mod. Sibling issues 1397, 1398, 1400, 1401 and 1402 probably need the same bump.

### Size
S to M: about 40 changed lines across go.mod and about 14 Dockerfiles (plus tests if any assert the pin). Rated M because of the number of files.

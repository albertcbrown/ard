---
role: engineer
status: done
attempt: 1
---
Bumps the Go toolchain and build-image pins from 1.27.4 to 1.27.5, which fixes the stdlib advisory (excessive allocations in media type parsing) reported by the cve scanner.

## Changes
- go.mod: added `toolchain go1.27.5`; `go mod tidy` made no other change.
- Dockerfile, deploy/agent/Dockerfile, the security-review Dockerfile and the eight scanner Dockerfiles (cve, lint, lts, trufflehog, trufflehog-history, error-codes, missing-tests, docs): `golang:1.27.5-trixie@sha256:9e90ede8…4e50`, with comments updated.

## Testing
Looked up the multi-arch index digest with `docker buildx imagetools inspect golang:1.27.5-trixie` (media type OCI index). Exactly one distinct golang pin remains across the repo. `go build ./...` and `go test ./internal/roles/...` pass. I did not run the rest of `go test ./...` or govulncheck.

## Open issues
- I did not cross-check the digest against the docker-library official-images file.
- Left alone: test files and recorded govulncheck/LTS fixtures that mention 1.27.4. They are mock data, not pins.

---
role: engineer
status: done
attempt: 1
---
Bumps the Go toolchain from 1.27.4 to 1.27.5 to fix the net/http IDNA CPU-consumption advisory reported for the standard library. The golang image pin now uses the 1.27.5-trixie multi-arch index digest, read from the registry with `docker buildx imagetools inspect`.

## Changes
- All eleven Dockerfiles that pinned the old golang image (root, deploy/agent, security-review, and the cve, docs, error-codes, lint, lts, missing-tests, trufflehog and trufflehog-history scanners): new tag and digest, plus tag mentions in comments.
- go.mod: `go 1.27` becomes `go 1.27.5`. `go mod tidy` leaves go.sum unchanged.
- cve_docker_integration_test.go: comment now says 1.27.5.

## Testing
`make lint test` passes. `govulncheck ./...` reports no vulnerabilities, so the sibling stdlib findings fixed in 1.27.5 are covered too. I did not build a Docker image. Test fixtures that only mention 1.27.4 as scan output are unchanged.

## Open issues
- Dockerfile and deploy/agent/Dockerfile are merge-protected paths, so the PR needs human approval.

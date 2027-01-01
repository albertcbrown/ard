---
role: engineer
status: needs-human
attempt: 1
---
The default branch already pins Go 1.27.5, the fixed version for this advisory, so there is nothing to change.

## Open issues
- `go.mod` has `toolchain go1.27.5`. Every Dockerfile (`Dockerfile`, `deploy/agent/Dockerfile`, the security-review reviewer and the scanners) already uses `golang:1.27.5-trixie@sha256:9e90ede8...`. The bump from #1397 has evidently merged.
- The only remaining `1.27.4` hits are test fixtures and comments in `internal/roles/testdata/`, `lts_test.go`, `lint_scan_test.go` and `cve_docker_integration_test.go`. The plan expects these to stay.
- The plan's step 4 would also change the `go 1.27` directive to `go 1.27.5`. I did not do it, because the toolchain line already forces 1.27.5. A maintainer can decide whether to change the directive as well.
- I did not run `govulncheck`. The next cve scan should tick the finding, and the issue can then be closed.

---
role: engineer
status: done
attempt: 1
---
Adds a Docker build check for every role Dockerfile (`make roles-build`, part A) and makes consecutive scanner failures visible in logs, the dashboard and the scanner page (part B). This round fixes the review findings.

## Changes
- `internal/roles/dockerbuild_test.go`: image tags are built from the sanitised path with leading `.` and `-` trimmed, then prefixed, so this repo's `.ard/` roles get valid tags (e.g. `ard-rolecheck:ard-scanners-lts`). The old `..-` strip is gone.
- `internal/ui/dashboard_test.go`: the row-marker expectation is now an explicit per-size table.
- Earlier work, unchanged: Makefile target, `internal/scanner/failing.go` tracker and its hooks, snapshot/servecmd wiring, dashboard and scanner page rendering, tests, goldens and docs.

## Testing
`go vet -tags dockerbuild ./internal/roles/` is clean. `go test ./internal/ui -run TestDashScannerFailing` passes. I did not run `make roles-build` (long Docker build).

## Review findings
- `internal/roles/dockerbuild_test.go` line 211: fixed. Tag trimming as described. The test already globs `.ard` roles, so they are built under the corrected tags.
- `internal/ui/dashboard_test.go` line 816: fixed. Explicit per-size expectations.
- `internal/snapshot/snapshot.go` line 705: not changed. Informational; `TestFailingThresholdsAgree` guards the duplicate.

## Open issues
- A human must wire `make roles-build` into a CI job; `.github/` is protected, so the PR description should name that job.
- `make lint` fails at `go vet ./...` on `internal/roles/testdata/docs/skips/src/_x.go`, which is not part of this change.

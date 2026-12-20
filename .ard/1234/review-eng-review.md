---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/roles/scanners/cve/scan"
    line: 543
    severity: low
    blocking: false
    message: |
      The sed pattern `^Scanned \(.*\) file.* found` is greedy, so a path that itself contains " file" could be split wrongly in the summary line.
      This only affects the stderr log, not stdout or findings. Anchor on ` file and found ` instead if it ever matters.
  - file: "internal/roles/cve_docker_integration_test.go"
    line: 95
    severity: info
    message: |
      TestIntegrationDockerEcosystems has not run anywhere: the worker's Docker daemon was down. It reuses the same helpers and assertions as the host test, but a maintainer should run `make cve-integration` once with Docker.
---
The change follows plan.md: the stderr summary leaves stdout unchanged, the unit tests cover the excluded, none-excluded and exit-128 cases, and the per-ecosystem integration, excluded-path and Docker tests plus the Makefile target and docs are all there. Approved, with two non-blocking notes.

## Checks
- `go test ./internal/roles/ -run TestScan -count=1`: passes, including the new `TestScanStderrSummary`.
- `go vet -tags integration ./internal/roles/`: clean.
- `make lint`: not run. The worker reported it exceeds the time limit and showed only an unrelated gofmt error on a testdata file.
- Integration and Docker tests: not run here (they need live osv-scanner, network and Docker). The worker reports the host tests passed against osv-scanner 2.7.1.
- Diff coverage: the new `scan` lines are exercised by `TestScanStderrSummary`. The new test helpers are exercised by the integration tests.

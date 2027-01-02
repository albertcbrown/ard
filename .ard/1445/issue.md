---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/labels

Issue #1445, filed by the `missing-tests` scanner from `7679e39e995dae0613451170925768976d604a03`.

## Findings

<!-- ard:findings -->
- [ ] internal/labels: OutstandingTriage has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/labels:OutstandingTriage sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/labels: OutstandingTriage has no test that calls it</summary>

`OutstandingTriage` in `internal/labels/waiting.go:15` (package `github.com/albertcbrown/ard/internal/labels`, exported).

- Statements run by the module's tests: 11 of 11
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/labels/waiting.go`

</details>


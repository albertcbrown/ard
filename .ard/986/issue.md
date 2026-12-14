---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/agent

Issue #986, filed by the `missing-tests` scanner from `a111494962f20577f981efdb51812ea333509e55`.

## Findings

<!-- ard:findings -->
- [ ] internal/agent: ResultSummary has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/agent:ResultSummary sev=low -->
- [ ] internal/agent: Summary has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/agent:Summary sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/agent: ResultSummary has no test that calls it</summary>

`ResultSummary` in `internal/agent/display.go:57` (package `github.com/albertcbrown/ard/internal/agent`, exported).

- Statements run by the module's tests: 5 of 6
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/agent/display.go`

</details>

<details><summary>internal/agent: Summary has no test that calls it</summary>

`Summary` in `internal/agent/display.go:43` (package `github.com/albertcbrown/ard/internal/agent`, exported).

- Statements run by the module's tests: 7 of 7
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/agent/display.go`

</details>


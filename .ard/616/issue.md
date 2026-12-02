---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/github/clienttest

Issue #616, filed by the `missing-tests` scanner from `d8c738b6a1ece5524c00a2d6cfa66520f3caa23a`.

## Findings

<!-- ard:findings -->
- [ ] internal/github/clienttest: WithEventualConsistency is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/github/clienttest:WithEventualConsistency sev=medium -->
- [ ] internal/github/clienttest: WithRequiredCheck is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/github/clienttest:WithRequiredCheck sev=medium -->
- [ ] internal/github/clienttest: WithRulesUnavailable is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/github/clienttest:WithRulesUnavailable sev=medium -->
<!-- /ard:findings -->

## Details

<details><summary>internal/github/clienttest: WithEventualConsistency is never run by tests</summary>

`WithEventualConsistency` in `internal/github/clienttest/suite.go:38` (package `github.com/albertcbrown/ard/internal/github/clienttest`, exported).

- Statements run by the module's tests: 0 of 2
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/github/clienttest/suite.go`

</details>

<details><summary>internal/github/clienttest: WithRequiredCheck is never run by tests</summary>

`WithRequiredCheck` in `internal/github/clienttest/suite.go:51` (package `github.com/albertcbrown/ard/internal/github/clienttest`, exported).

- Statements run by the module's tests: 0 of 2
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/github/clienttest/suite.go`

</details>

<details><summary>internal/github/clienttest: WithRulesUnavailable is never run by tests</summary>

`WithRulesUnavailable` in `internal/github/clienttest/suite.go:58` (package `github.com/albertcbrown/ard/internal/github/clienttest`, exported).

- Statements run by the module's tests: 0 of 2
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/github/clienttest/suite.go`

</details>


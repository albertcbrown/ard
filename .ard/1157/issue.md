---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/controller

Issue #1157, filed by the `missing-tests` scanner from `4fd5e82b1d0649d001a9c99e41fc76c28d88e398`.

## Findings

<!-- ard:findings -->
- [ ] internal/controller: OutcomeRecorder.SetQueue has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/controller:OutcomeRecorder.SetQueue sev=low -->
- [ ] internal/controller: Owners has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/controller:Owners sev=low -->
- [ ] internal/controller: hasStage is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/controller:hasStage sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/controller: OutcomeRecorder.SetQueue has no test that calls it</summary>

`OutcomeRecorder.SetQueue` in `internal/controller/outcome.go:99` (package `github.com/albertcbrown/ard/internal/controller`, exported).

- Statements run by the module's tests: 3 of 3
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/controller/outcome.go`

</details>

<details><summary>internal/controller: Owners has no test that calls it</summary>

`Owners` in `internal/controller/approvals.go:121` (package `github.com/albertcbrown/ard/internal/controller`, exported).

- Statements run by the module's tests: 14 of 21
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/controller/approvals.go`

</details>

<details><summary>internal/controller: hasStage is never run by tests</summary>

`hasStage` in `internal/controller/approvals.go:111` (package `github.com/albertcbrown/ard/internal/controller`, unexported).

- Statements run by the module's tests: 0 of 4
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/controller/approvals.go`

</details>


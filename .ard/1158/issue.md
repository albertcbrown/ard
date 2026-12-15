---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/costblock

Issue #1158, filed by the `missing-tests` scanner from `4fd5e82b1d0649d001a9c99e41fc76c28d88e398`.

## Findings

<!-- ard:findings -->
- [ ] internal/costblock: Locate has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/costblock:Locate sev=low -->
- [ ] internal/costblock: ValidRow has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/costblock:ValidRow sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/costblock: Locate has no test that calls it</summary>

`Locate` in `internal/costblock/costblock.go:301` (package `github.com/albertcbrown/ard/internal/costblock`, exported).

- Statements run by the module's tests: 10 of 11
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/costblock/costblock.go`

</details>

<details><summary>internal/costblock: ValidRow has no test that calls it</summary>

`ValidRow` in `internal/costblock/costblock.go:81` (package `github.com/albertcbrown/ard/internal/costblock`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/costblock/costblock.go`

</details>


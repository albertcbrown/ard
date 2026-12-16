---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/budget

Issue #1154, filed by the `missing-tests` scanner from `4fd5e82b1d0649d001a9c99e41fc76c28d88e398`.

## Findings

<!-- ard:findings -->
- [ ] internal/budget: Ceiling has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/budget:Ceiling sev=low -->
- [ ] internal/budget: Override.SetLog has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/budget:Override.SetLog sev=low -->
- [ ] internal/budget: TokenCap.Blocked has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/budget:TokenCap.Blocked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/budget: Ceiling has no test that calls it</summary>

`Ceiling` in `internal/budget/override.go:36` (package `github.com/albertcbrown/ard/internal/budget`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/budget/override.go`

</details>

<details><summary>internal/budget: Override.SetLog has no test that calls it</summary>

`Override.SetLog` in `internal/budget/override.go:26` (package `github.com/albertcbrown/ard/internal/budget`, exported).

- Statements run by the module's tests: 3 of 3
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/budget/override.go`

</details>

<details><summary>internal/budget: TokenCap.Blocked has no test that calls it</summary>

`TokenCap.Blocked` in `internal/budget/tokens.go:80` (package `github.com/albertcbrown/ard/internal/budget`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/budget/tokens.go`

</details>


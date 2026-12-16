---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/prgate

Issue #1170, filed by the `missing-tests` scanner from `4fd5e82b1d0649d001a9c99e41fc76c28d88e398`.

## Findings

<!-- ard:findings -->
- [ ] internal/prgate: Blocked has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/prgate:Blocked sev=low -->
- [ ] internal/prgate: HasAny has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/prgate:HasAny sev=low -->
- [ ] internal/prgate: HasLabel has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/prgate:HasLabel sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/prgate: Blocked has no test that calls it</summary>

`Blocked` in `internal/prgate/prgate.go:41` (package `github.com/albertcbrown/ard/internal/prgate`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/prgate/prgate.go`

</details>

<details><summary>internal/prgate: HasAny has no test that calls it</summary>

`HasAny` in `internal/prgate/prgate.go:83` (package `github.com/albertcbrown/ard/internal/prgate`, exported).

- Statements run by the module's tests: 4 of 4
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/prgate/prgate.go`

</details>

<details><summary>internal/prgate: HasLabel has no test that calls it</summary>

`HasLabel` in `internal/prgate/prgate.go:73` (package `github.com/albertcbrown/ard/internal/prgate`, exported).

- Statements run by the module's tests: 4 of 4
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/prgate/prgate.go`

</details>


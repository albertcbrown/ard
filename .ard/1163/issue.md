---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/gitx

Issue #1163, filed by the `missing-tests` scanner from `4fd5e82b1d0649d001a9c99e41fc76c28d88e398`.

## Findings

<!-- ard:findings -->
- [ ] internal/gitx: Git.AddForce has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/gitx:Git.AddForce sev=low -->
- [ ] internal/gitx: Git.CleanAll has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/gitx:Git.CleanAll sev=low -->
- [ ] internal/gitx: Git.DirtyPaths has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/gitx:Git.DirtyPaths sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/gitx: Git.AddForce has no test that calls it</summary>

`Git.AddForce` in `internal/gitx/local.go:338` (package `github.com/albertcbrown/ard/internal/gitx`, exported).

- Statements run by the module's tests: 3 of 4
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/gitx/local.go`

</details>

<details><summary>internal/gitx: Git.CleanAll has no test that calls it</summary>

`Git.CleanAll` in `internal/gitx/local.go:330` (package `github.com/albertcbrown/ard/internal/gitx`, exported).

- Statements run by the module's tests: 2 of 3
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/gitx/local.go`

</details>

<details><summary>internal/gitx: Git.DirtyPaths has no test that calls it</summary>

`Git.DirtyPaths` in `internal/gitx/gitx.go:146` (package `github.com/albertcbrown/ard/internal/gitx`, exported).

- Statements run by the module's tests: 11 of 13
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/gitx/gitx.go`

</details>


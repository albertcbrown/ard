---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/gitx

Issue #1164, filed by the `missing-tests` scanner from `4fd5e82b1d0649d001a9c99e41fc76c28d88e398`.

## Findings

<!-- ard:findings -->
- [ ] internal/gitx: Git.EntryAt has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/gitx:Git.EntryAt sev=low -->
- [ ] internal/gitx: Git.FullVersion has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/gitx:Git.FullVersion sev=low -->
- [ ] internal/gitx: Git.ResetHard has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/gitx:Git.ResetHard sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/gitx: Git.EntryAt has no test that calls it</summary>

`Git.EntryAt` in `internal/gitx/local.go:690` (package `github.com/albertcbrown/ard/internal/gitx`, exported).

- Statements run by the module's tests: 14 of 19
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/gitx/local.go`

</details>

<details><summary>internal/gitx: Git.FullVersion has no test that calls it</summary>

`Git.FullVersion` in `internal/gitx/version.go:56` (package `github.com/albertcbrown/ard/internal/gitx`, exported).

- Statements run by the module's tests: 4 of 4
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/gitx/version.go`

</details>

<details><summary>internal/gitx: Git.ResetHard has no test that calls it</summary>

`Git.ResetHard` in `internal/gitx/local.go:322` (package `github.com/albertcbrown/ard/internal/gitx`, exported).

- Statements run by the module's tests: 2 of 3
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/gitx/local.go`

</details>


---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/executor/workspace

Issue #1288, filed by the `missing-tests` scanner from `9fb9f17b808aafbb16adec8486836cd2113557f1`.

## Findings

<!-- ard:findings -->
- [ ] internal/executor/workspace: IsULID has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/executor/workspace:IsULID sev=low -->
- [ ] internal/executor/workspace: JobSuffix has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/executor/workspace:JobSuffix sev=low -->
- [ ] internal/executor/workspace: OwnEntry has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/executor/workspace:OwnEntry sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/executor/workspace: IsULID has no test that calls it</summary>

`IsULID` in `internal/executor/workspace/entries.go:16` (package `github.com/albertcbrown/ard/internal/executor/workspace`, exported).

- Statements run by the module's tests: 5 of 6
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/executor/workspace/entries.go`

</details>

<details><summary>internal/executor/workspace: JobSuffix has no test that calls it</summary>

`JobSuffix` in `internal/executor/workspace/entries.go:31` (package `github.com/albertcbrown/ard/internal/executor/workspace`, exported).

- Statements run by the module's tests: 9 of 9
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/executor/workspace/entries.go`

</details>

<details><summary>internal/executor/workspace: OwnEntry has no test that calls it</summary>

`OwnEntry` in `internal/executor/workspace/entries.go:48` (package `github.com/albertcbrown/ard/internal/executor/workspace`, exported).

- Statements run by the module's tests: 3 of 3
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/executor/workspace/entries.go`

</details>


---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/executor/workspace

Issue #1162, filed by the `missing-tests` scanner from `4fd5e82b1d0649d001a9c99e41fc76c28d88e398`.

## Findings

<!-- ard:findings -->
- [ ] internal/executor/workspace: ChmodReadOnly has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/executor/workspace:ChmodReadOnly sev=low -->
- [ ] internal/executor/workspace: MakeHome has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/executor/workspace:MakeHome sev=low -->
- [ ] internal/executor/workspace: defaultSidecarURL is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/executor/workspace:defaultSidecarURL sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/executor/workspace: ChmodReadOnly has no test that calls it</summary>

`ChmodReadOnly` in `internal/executor/workspace/fs.go:10` (package `github.com/albertcbrown/ard/internal/executor/workspace`, exported).

- Statements run by the module's tests: 5 of 7
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/executor/workspace/fs.go`

</details>

<details><summary>internal/executor/workspace: MakeHome has no test that calls it</summary>

`MakeHome` in `internal/executor/workspace/populate.go:76` (package `github.com/albertcbrown/ard/internal/executor/workspace`, exported).

- Statements run by the module's tests: 5 of 8
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/executor/workspace/populate.go`

</details>

<details><summary>internal/executor/workspace: defaultSidecarURL is never run by tests</summary>

`defaultSidecarURL` in `internal/executor/workspace/sidecar.go:34` (package `github.com/albertcbrown/ard/internal/executor/workspace`, unexported).

- Statements run by the module's tests: 0 of 1
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/executor/workspace/sidecar.go`

</details>


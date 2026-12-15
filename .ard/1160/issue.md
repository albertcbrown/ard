---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/executor/local

Issue #1160, filed by the `missing-tests` scanner from `4fd5e82b1d0649d001a9c99e41fc76c28d88e398`.

## Findings

<!-- ard:findings -->
- [ ] internal/executor/local: ExecGit has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/executor/local:ExecGit sev=low -->
- [ ] internal/executor/local: HostReach has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/executor/local:HostReach sev=low -->
- [ ] internal/executor/local: Local.dockerKill is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/executor/local:Local.dockerKill sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/executor/local: ExecGit has no test that calls it</summary>

`ExecGit` in `internal/executor/local/git.go:108` (package `github.com/albertcbrown/ard/internal/executor/local`, exported).

- Statements run by the module's tests: 3 of 3
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/executor/local/git.go`

</details>

<details><summary>internal/executor/local: HostReach has no test that calls it</summary>

`HostReach` in `internal/executor/local/hostwarn.go:22` (package `github.com/albertcbrown/ard/internal/executor/local`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/executor/local/hostwarn.go`

</details>

<details><summary>internal/executor/local: Local.dockerKill is never run by tests</summary>

`Local.dockerKill` in `internal/executor/local/docker.go:167` (package `github.com/albertcbrown/ard/internal/executor/local`, unexported).

- Statements run by the module's tests: 0 of 3
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/executor/local/docker.go`

</details>


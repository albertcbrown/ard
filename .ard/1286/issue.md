---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/executor/local

Issue #1286, filed by the `missing-tests` scanner from `9fb9f17b808aafbb16adec8486836cd2113557f1`.

## Findings

<!-- ard:findings -->
- [ ] internal/executor/local: Local.RemoveWorkEntry is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/executor/local:Local.RemoveWorkEntry sev=medium -->
- [ ] internal/executor/local: Local.WorkEntries has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/executor/local:Local.WorkEntries sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/executor/local: Local.RemoveWorkEntry is never run by tests</summary>

`Local.RemoveWorkEntry` in `internal/executor/local/local.go:253` (package `github.com/albertcbrown/ard/internal/executor/local`, exported).

- Statements run by the module's tests: 0 of 1
- Named by a test: yes

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/executor/local/local.go`

</details>

<details><summary>internal/executor/local: Local.WorkEntries has no test that calls it</summary>

`Local.WorkEntries` in `internal/executor/local/local.go:248` (package `github.com/albertcbrown/ard/internal/executor/local`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/executor/local/local.go`

</details>


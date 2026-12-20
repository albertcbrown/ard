---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/starterdrift

Issue #1293, filed by the `missing-tests` scanner from `9fb9f17b808aafbb16adec8486836cd2113557f1`.

## Findings

<!-- ard:findings -->
- [ ] internal/starterdrift: CheckSnapshot has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/starterdrift:CheckSnapshot sev=low -->
- [ ] internal/starterdrift: ParseLock has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/starterdrift:ParseLock sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/starterdrift: CheckSnapshot has no test that calls it</summary>

`CheckSnapshot` in `internal/starterdrift/origin.go:34` (package `github.com/albertcbrown/ard/internal/starterdrift`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/starterdrift/origin.go`

</details>

<details><summary>internal/starterdrift: ParseLock has no test that calls it</summary>

`ParseLock` in `internal/starterdrift/lock.go:40` (package `github.com/albertcbrown/ard/internal/starterdrift`, exported).

- Statements run by the module's tests: 23 of 24
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/starterdrift/lock.go`

</details>


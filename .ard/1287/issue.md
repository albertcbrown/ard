---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/scanner

Issue #1287, filed by the `missing-tests` scanner from `9fb9f17b808aafbb16adec8486836cd2113557f1`.

## Findings

<!-- ard:findings -->
- [ ] internal/scanner: SyntheticOpen is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/scanner:SyntheticOpen sev=medium -->
- [ ] internal/scanner: FirstLine has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/scanner:FirstLine sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/scanner: SyntheticOpen is never run by tests</summary>

`SyntheticOpen` in `internal/scanner/pipeline.go:702` (package `github.com/albertcbrown/ard/internal/scanner`, exported).

- Statements run by the module's tests: 0 of 4
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/scanner/pipeline.go`

</details>

<details><summary>internal/scanner: FirstLine has no test that calls it</summary>

`FirstLine` in `internal/scanner/failing.go:31` (package `github.com/albertcbrown/ard/internal/scanner`, exported).

- Statements run by the module's tests: 10 of 10
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/scanner/failing.go`

</details>


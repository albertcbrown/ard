---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/operator

Issue #1431, filed by the `missing-tests` scanner from `dc10e755dff6d6be940afe943778a9b5db11925f`.

## Findings

<!-- ard:findings -->
- [ ] internal/operator: NeedsHumanAdded has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/operator:NeedsHumanAdded sev=low -->
- [ ] internal/operator: opError.Error is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/operator:opError.Error sev=low -->
- [ ] internal/operator: opError.Unwrap is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/operator:opError.Unwrap sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/operator: NeedsHumanAdded has no test that calls it</summary>

`NeedsHumanAdded` in `internal/operator/record.go:182` (package `github.com/albertcbrown/ard/internal/operator`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/operator/record.go`

</details>

<details><summary>internal/operator: opError.Error is never run by tests</summary>

`opError.Error` in `internal/operator/writer.go:141` (package `github.com/albertcbrown/ard/internal/operator`, unexported).

- Statements run by the module's tests: 0 of 1
- Named by a test: yes

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/operator/writer.go`

</details>

<details><summary>internal/operator: opError.Unwrap is never run by tests</summary>

`opError.Unwrap` in `internal/operator/writer.go:142` (package `github.com/albertcbrown/ard/internal/operator`, unexported).

- Statements run by the module's tests: 0 of 1
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/operator/writer.go`

</details>


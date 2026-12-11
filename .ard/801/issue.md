---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/setupcmd

Issue #801, filed by the `missing-tests` scanner from `bcd2b8ac25238a7cfeb9aee1df89b89aa86bf4f1`.

## Findings

<!-- ard:findings -->
- [ ] internal/setupcmd: Conversion.GoString is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/setupcmd:Conversion.GoString sev=medium -->
- [ ] internal/setupcmd: CreateApp is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/setupcmd:CreateApp sev=medium -->
- [ ] internal/setupcmd: DefaultKeyPath is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/setupcmd:DefaultKeyPath sev=medium -->
<!-- /ard:findings -->

## Details

<details><summary>internal/setupcmd: Conversion.GoString is never run by tests</summary>

`Conversion.GoString` in `internal/setupcmd/convert.go:29` (package `github.com/albertcbrown/ard/internal/setupcmd`, exported).

- Statements run by the module's tests: 0 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/setupcmd/convert.go`

</details>

<details><summary>internal/setupcmd: CreateApp is never run by tests</summary>

`CreateApp` in `internal/setupcmd/createapp.go:76` (package `github.com/albertcbrown/ard/internal/setupcmd`, exported).

- Statements run by the module's tests: 0 of 2
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/setupcmd/createapp.go`

</details>

<details><summary>internal/setupcmd: DefaultKeyPath is never run by tests</summary>

`DefaultKeyPath` in `internal/setupcmd/keyfile.go:13` (package `github.com/albertcbrown/ard/internal/setupcmd`, exported).

- Statements run by the module's tests: 0 of 4
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/setupcmd/keyfile.go`

</details>


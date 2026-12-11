---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/setupcmd

Issue #802, filed by the `missing-tests` scanner from `bcd2b8ac25238a7cfeb9aee1df89b89aa86bf4f1`.

## Findings

<!-- ard:findings -->
- [ ] internal/setupcmd: confirm is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/setupcmd:confirm sev=low -->
- [ ] internal/setupcmd: openBrowser is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/setupcmd:openBrowser sev=low -->
- [ ] internal/setupcmd: operatorToken is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/setupcmd:operatorToken sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/setupcmd: confirm is never run by tests</summary>

`confirm` in `internal/setupcmd/cmd.go:154` (package `github.com/albertcbrown/ard/internal/setupcmd`, unexported).

- Statements run by the module's tests: 0 of 10
- Named by a test: yes

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/setupcmd/cmd.go`

</details>

<details><summary>internal/setupcmd: openBrowser is never run by tests</summary>

`openBrowser` in `internal/setupcmd/createapp.go:213` (package `github.com/albertcbrown/ard/internal/setupcmd`, unexported).

- Statements run by the module's tests: 0 of 6
- Named by a test: yes

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/setupcmd/createapp.go`

</details>

<details><summary>internal/setupcmd: operatorToken is never run by tests</summary>

`operatorToken` in `internal/setupcmd/cmd.go:139` (package `github.com/albertcbrown/ard/internal/setupcmd`, unexported).

- Statements run by the module's tests: 0 of 7
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/setupcmd/cmd.go`

</details>


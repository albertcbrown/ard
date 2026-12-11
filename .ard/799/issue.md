---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/servecmd

Issue #799, filed by the `missing-tests` scanner from `bcd2b8ac25238a7cfeb9aee1df89b89aa86bf4f1`.

## Findings

<!-- ard:findings -->
- [ ] internal/servecmd: controls.SlotDown is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/servecmd:controls.SlotDown sev=low -->
- [ ] internal/servecmd: controls.SlotUp is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/servecmd:controls.SlotUp sev=low -->
- [ ] internal/servecmd: controls.cfgMax is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/servecmd:controls.cfgMax sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/servecmd: controls.SlotDown is never run by tests</summary>

`controls.SlotDown` in `internal/servecmd/controls.go:64` (package `github.com/albertcbrown/ard/internal/servecmd`, unexported).

- Statements run by the module's tests: 0 of 1
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/servecmd/controls.go`

</details>

<details><summary>internal/servecmd: controls.SlotUp is never run by tests</summary>

`controls.SlotUp` in `internal/servecmd/controls.go:63` (package `github.com/albertcbrown/ard/internal/servecmd`, unexported).

- Statements run by the module's tests: 0 of 1
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/servecmd/controls.go`

</details>

<details><summary>internal/servecmd: controls.cfgMax is never run by tests</summary>

`controls.cfgMax` in `internal/servecmd/controls.go:20` (package `github.com/albertcbrown/ard/internal/servecmd`, unexported).

- Statements run by the module's tests: 0 of 3
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/servecmd/controls.go`

</details>


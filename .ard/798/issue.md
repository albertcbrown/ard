---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/servecmd

Issue #798, filed by the `missing-tests` scanner from `bcd2b8ac25238a7cfeb9aee1df89b89aa86bf4f1`.

## Findings

<!-- ard:findings -->
- [ ] internal/servecmd: RebuildState is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/servecmd:RebuildState sev=medium -->
- [ ] internal/servecmd: Serve is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/servecmd:Serve sev=medium -->
- [ ] internal/servecmd: buildReader is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/servecmd:buildReader sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/servecmd: RebuildState is never run by tests</summary>

`RebuildState` in `internal/servecmd/rebuild.go:25` (package `github.com/albertcbrown/ard/internal/servecmd`, exported).

- Statements run by the module's tests: 0 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/servecmd/rebuild.go`

</details>

<details><summary>internal/servecmd: Serve is never run by tests</summary>

`Serve` in `internal/servecmd/serve.go:92` (package `github.com/albertcbrown/ard/internal/servecmd`, exported).

- Statements run by the module's tests: 0 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/servecmd/serve.go`

</details>

<details><summary>internal/servecmd: buildReader is never run by tests</summary>

`buildReader` in `internal/servecmd/rebuild.go:31` (package `github.com/albertcbrown/ard/internal/servecmd`, unexported).

- Statements run by the module's tests: 0 of 7
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/servecmd/rebuild.go`

</details>


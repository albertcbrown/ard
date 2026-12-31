---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/closeout

Issue #1425, filed by the `missing-tests` scanner from `e3961dfb3a406e6644badd8a18570ec00b9ec3d7`.

## Findings

<!-- ard:findings -->
- [ ] internal/closeout: LinesOf is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/closeout:LinesOf sev=medium -->
- [ ] internal/closeout: RenderScope is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/closeout:RenderScope sev=medium -->
- [ ] internal/closeout: ScopeOf has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/closeout:ScopeOf sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/closeout: LinesOf is never run by tests</summary>

`LinesOf` in `internal/closeout/network.go:283` (package `github.com/albertcbrown/ard/internal/closeout`, exported).

- Statements run by the module's tests: 0 of 10
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/closeout/network.go`

</details>

<details><summary>internal/closeout: RenderScope is never run by tests</summary>

`RenderScope` in `internal/closeout/network.go:265` (package `github.com/albertcbrown/ard/internal/closeout`, exported).

- Statements run by the module's tests: 0 of 11
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/closeout/network.go`

</details>

<details><summary>internal/closeout: ScopeOf has no test that calls it</summary>

`ScopeOf` in `internal/closeout/network.go:247` (package `github.com/albertcbrown/ard/internal/closeout`, exported).

- Statements run by the module's tests: 7 of 10
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/closeout/network.go`

</details>


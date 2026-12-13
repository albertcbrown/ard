---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/ui

Issue #843, filed by the `missing-tests` scanner from `045326acebe7b2878620c81b9dbaa4e160fbddc9`.

## Findings

<!-- ard:findings -->
- [ ] internal/ui: Model.View is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/ui:Model.View sev=medium -->
- [ ] internal/ui: OpenBrowser is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/ui:OpenBrowser sev=medium -->
- [ ] internal/ui: PRURL has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/ui:PRURL sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/ui: Model.View is never run by tests</summary>

`Model.View` in `internal/ui/model.go:309` (package `github.com/albertcbrown/ard/internal/ui`, exported).

- Statements run by the module's tests: 0 of 3
- Named by a test: yes

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/ui/model.go`

</details>

<details><summary>internal/ui: OpenBrowser is never run by tests</summary>

`OpenBrowser` in `internal/ui/keys.go:21` (package `github.com/albertcbrown/ard/internal/ui`, exported).

- Statements run by the module's tests: 0 of 9
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/ui/keys.go`

</details>

<details><summary>internal/ui: PRURL has no test that calls it</summary>

`PRURL` in `internal/ui/keys.go:35` (package `github.com/albertcbrown/ard/internal/ui`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/ui/keys.go`

</details>


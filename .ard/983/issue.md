---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/ui

Issue #983, filed by the `missing-tests` scanner from `a111494962f20577f981efdb51812ea333509e55`.

## Findings

<!-- ard:findings -->
- [ ] internal/ui: Model.WithRelated is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/ui:Model.WithRelated sev=medium -->
- [ ] internal/ui: Model.jobScrollBy is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/ui:Model.jobScrollBy sev=low -->
- [ ] internal/ui: blockerRow is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/ui:blockerRow sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/ui: Model.WithRelated is never run by tests</summary>

`Model.WithRelated` in `internal/ui/related.go:46` (package `github.com/albertcbrown/ard/internal/ui`, exported).

- Statements run by the module's tests: 0 of 2
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/ui/related.go`

</details>

<details><summary>internal/ui: Model.jobScrollBy is never run by tests</summary>

`Model.jobScrollBy` in `internal/ui/jobpage.go:263` (package `github.com/albertcbrown/ard/internal/ui`, unexported).

- Statements run by the module's tests: 0 of 3
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/ui/jobpage.go`

</details>

<details><summary>internal/ui: blockerRow is never run by tests</summary>

`blockerRow` in `internal/ui/related.go:138` (package `github.com/albertcbrown/ard/internal/ui`, unexported).

- Statements run by the module's tests: 0 of 6
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/ui/related.go`

</details>


---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/ui

Issue #984, filed by the `missing-tests` scanner from `a111494962f20577f981efdb51812ea333509e55`.

## Findings

<!-- ard:findings -->
- [ ] internal/ui: checkbox is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/ui:checkbox sev=low -->
- [ ] internal/ui: ilBarRows is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/ui:ilBarRows sev=low -->
- [ ] internal/ui: jobName is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/ui:jobName sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/ui: checkbox is never run by tests</summary>

`checkbox` in `internal/ui/issuelist.go:584` (package `github.com/albertcbrown/ard/internal/ui`, unexported).

- Statements run by the module's tests: 0 of 3
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/ui/issuelist.go`

</details>

<details><summary>internal/ui: ilBarRows is never run by tests</summary>

`ilBarRows` in `internal/ui/issuelist.go:562` (package `github.com/albertcbrown/ard/internal/ui`, unexported).

- Statements run by the module's tests: 0 of 15
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/ui/issuelist.go`

</details>

<details><summary>internal/ui: jobName is never run by tests</summary>

`jobName` in `internal/ui/detail.go:202` (package `github.com/albertcbrown/ard/internal/ui`, unexported).

- Statements run by the module's tests: 0 of 1
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/ui/detail.go`

</details>


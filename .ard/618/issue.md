---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/labels/labelsync

Issue #618, filed by the `missing-tests` scanner from `d8c738b6a1ece5524c00a2d6cfa66520f3caa23a`.

## Findings

<!-- ard:findings -->
- [ ] internal/labels/labelsync: Command is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/labels/labelsync:Command sev=medium -->
<!-- /ard:findings -->

## Details

<details><summary>internal/labels/labelsync: Command is never run by tests</summary>

`Command` in `internal/labels/labelsync/cmd.go:26` (package `github.com/albertcbrown/ard/internal/labels/labelsync`, exported).

- Statements run by the module's tests: 0 of 11
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/labels/labelsync/cmd.go`

</details>


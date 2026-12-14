---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/ui

Issue #985, filed by the `missing-tests` scanner from `a111494962f20577f981efdb51812ea333509e55`.

## Findings

<!-- ard:findings -->
- [ ] internal/ui: openText is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/ui:openText sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/ui: openText is never run by tests</summary>

`openText` in `internal/ui/detail.go:605` (package `github.com/albertcbrown/ard/internal/ui`, unexported).

- Statements run by the module's tests: 0 of 4
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/ui/detail.go`

</details>


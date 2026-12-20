---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/ui

Issue #1294, filed by the `missing-tests` scanner from `9fb9f17b808aafbb16adec8486836cd2113557f1`.

## Findings

<!-- ard:findings -->
- [ ] internal/ui: keepStyledMatching is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/ui:keepStyledMatching sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/ui: keepStyledMatching is never run by tests</summary>

`keepStyledMatching` in `internal/ui/logfilter.go:219` (package `github.com/albertcbrown/ard/internal/ui`, unexported).

- Statements run by the module's tests: 0 of 5
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/ui/logfilter.go`

</details>


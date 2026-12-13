---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/timefmt

Issue #840, filed by the `missing-tests` scanner from `045326acebe7b2878620c81b9dbaa4e160fbddc9`.

## Findings

<!-- ard:findings -->
- [ ] internal/timefmt: Zone.ClockSec is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/timefmt:Zone.ClockSec sev=medium -->
- [ ] internal/timefmt: IsSet has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/timefmt:IsSet sev=low -->
- [ ] internal/timefmt: LogReplaceAttrCurrent has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/timefmt:LogReplaceAttrCurrent sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/timefmt: Zone.ClockSec is never run by tests</summary>

`Zone.ClockSec` in `internal/timefmt/timefmt.go:71` (package `github.com/albertcbrown/ard/internal/timefmt`, exported).

- Statements run by the module's tests: 0 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/timefmt/timefmt.go`

</details>

<details><summary>internal/timefmt: IsSet has no test that calls it</summary>

`IsSet` in `internal/timefmt/timefmt.go:114` (package `github.com/albertcbrown/ard/internal/timefmt`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/timefmt/timefmt.go`

</details>

<details><summary>internal/timefmt: LogReplaceAttrCurrent has no test that calls it</summary>

`LogReplaceAttrCurrent` in `internal/timefmt/timefmt.go:119` (package `github.com/albertcbrown/ard/internal/timefmt`, exported).

- Statements run by the module's tests: 4 of 4
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/timefmt/timefmt.go`

</details>


---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/prwatch

Issue #679, filed by the `missing-tests` scanner from `a7e22fad1bfc6d9ccaa53cdec33077233971d80a`.

## Findings

<!-- ard:findings -->
- [ ] internal/prwatch: Loop.TickTimeout is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/prwatch:Loop.TickTimeout sev=medium -->
- [ ] internal/prwatch: Loop.appID is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/prwatch:Loop.appID sev=low -->
- [ ] internal/prwatch: tick.logOnce is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/prwatch:tick.logOnce sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/prwatch: Loop.TickTimeout is never run by tests</summary>

`Loop.TickTimeout` in `internal/prwatch/loop.go:107` (package `github.com/albertcbrown/ard/internal/prwatch`, exported).

- Statements run by the module's tests: 0 of 1
- Named by a test: yes

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/prwatch/loop.go`

</details>

<details><summary>internal/prwatch: Loop.appID is never run by tests</summary>

`Loop.appID` in `internal/prwatch/loop.go:224` (package `github.com/albertcbrown/ard/internal/prwatch`, unexported).

- Statements run by the module's tests: 0 of 12
- Named by a test: yes

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/prwatch/loop.go`

</details>

<details><summary>internal/prwatch: tick.logOnce is never run by tests</summary>

`tick.logOnce` in `internal/prwatch/loop.go:197` (package `github.com/albertcbrown/ard/internal/prwatch`, unexported).

- Statements run by the module's tests: 0 of 8
- Named by a test: no

Fixed when the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/prwatch/loop.go`

</details>


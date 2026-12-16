---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/limits/notify

Issue #1169, filed by the `missing-tests` scanner from `4fd5e82b1d0649d001a9c99e41fc76c28d88e398`.

## Findings

<!-- ard:findings -->
- [ ] internal/limits/notify: RenderNoSignal has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/limits/notify:RenderNoSignal sev=low -->
- [ ] internal/limits/notify: RenderPause has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/limits/notify:RenderPause sev=low -->
- [ ] internal/limits/notify: RenderResume has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/limits/notify:RenderResume sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/limits/notify: RenderNoSignal has no test that calls it</summary>

`RenderNoSignal` in `internal/limits/notify/notify.go:266` (package `github.com/albertcbrown/ard/internal/limits/notify`, exported).

- Statements run by the module's tests: 4 of 4
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/limits/notify/notify.go`

</details>

<details><summary>internal/limits/notify: RenderPause has no test that calls it</summary>

`RenderPause` in `internal/limits/notify/notify.go:246` (package `github.com/albertcbrown/ard/internal/limits/notify`, exported).

- Statements run by the module's tests: 7 of 7
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/limits/notify/notify.go`

</details>

<details><summary>internal/limits/notify: RenderResume has no test that calls it</summary>

`RenderResume` in `internal/limits/notify/notify.go:258` (package `github.com/albertcbrown/ard/internal/limits/notify`, exported).

- Statements run by the module's tests: 4 of 4
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/limits/notify/notify.go`

</details>


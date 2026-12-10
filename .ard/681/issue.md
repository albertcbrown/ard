---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/reviewfix

Issue #681, filed by the `missing-tests` scanner from `a7e22fad1bfc6d9ccaa53cdec33077233971d80a`.

## Findings

<!-- ard:findings -->
- [ ] internal/reviewfix: Loop.TickTimeout is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/reviewfix:Loop.TickTimeout sev=medium -->
- [ ] internal/reviewfix: Loop.RequestRound has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/reviewfix:Loop.RequestRound sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/reviewfix: Loop.TickTimeout is never run by tests</summary>

`Loop.TickTimeout` in `internal/reviewfix/loop.go:95` (package `github.com/albertcbrown/ard/internal/reviewfix`, exported).

- Statements run by the module's tests: 0 of 1
- Named by a test: yes

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/reviewfix/loop.go`

</details>

<details><summary>internal/reviewfix: Loop.RequestRound has no test that calls it</summary>

`Loop.RequestRound` in `internal/reviewfix/round.go:107` (package `github.com/albertcbrown/ard/internal/reviewfix`, exported).

- Statements run by the module's tests: 10 of 12
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/reviewfix/round.go`

</details>


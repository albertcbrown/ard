---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/mirror

Issue #1151, filed by the `missing-tests` scanner from `4fd5e82b1d0649d001a9c99e41fc76c28d88e398`.

## Findings

<!-- ard:findings -->
- [ ] internal/mirror: Mirror.Drop is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/mirror:Mirror.Drop sev=medium -->
- [ ] internal/mirror: Staleness.LastPoll is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/mirror:Staleness.LastPoll sev=medium -->
- [ ] internal/mirror: StaleAfter has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/mirror:StaleAfter sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/mirror: Mirror.Drop is never run by tests</summary>

`Mirror.Drop` in `internal/mirror/mirror.go:266` (package `github.com/albertcbrown/ard/internal/mirror`, exported).

- Statements run by the module's tests: 0 of 3
- Named by a test: yes

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/mirror/mirror.go`

</details>

<details><summary>internal/mirror: Staleness.LastPoll is never run by tests</summary>

`Staleness.LastPoll` in `internal/mirror/stale.go:49` (package `github.com/albertcbrown/ard/internal/mirror`, exported).

- Statements run by the module's tests: 0 of 4
- Named by a test: yes

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/mirror/stale.go`

</details>

<details><summary>internal/mirror: StaleAfter has no test that calls it</summary>

`StaleAfter` in `internal/mirror/stale.go:10` (package `github.com/albertcbrown/ard/internal/mirror`, exported).

- Statements run by the module's tests: 1 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/mirror/stale.go`

</details>


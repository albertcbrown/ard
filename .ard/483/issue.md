---
role: missing-tests
status: done
attempt: 1
---
# missing-tests: findings in go:github.com/albertcbrown/ard/internal/closeout

Issue #483, filed by the `missing-tests` scanner from `8ef8fdd5ef5962382179d6d32c8be7eaf71e2172`.

## Findings

<!-- ard:findings -->
- [ ] internal/closeout: NewCommitter is never run by tests <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/closeout:NewCommitter sev=medium -->
- [ ] internal/closeout: NetworkRound has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/closeout:NetworkRound sev=low -->
- [ ] internal/closeout: ReviewChanged has no test that calls it <!-- ard:fp=missing-tests:go:github.com/albertcbrown/ard/internal/closeout:ReviewChanged sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>internal/closeout: NewCommitter is never run by tests</summary>

`NewCommitter` in `internal/closeout/commit.go:17` (package `github.com/albertcbrown/ard/internal/closeout`, exported).

- Statements run by the module's tests: 0 of 1
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/closeout/commit.go`

</details>

<details><summary>internal/closeout: NetworkRound has no test that calls it</summary>

`NetworkRound` in `internal/closeout/network.go:29` (package `github.com/albertcbrown/ard/internal/closeout`, exported).

- Statements run by the module's tests: 7 of 7
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/closeout/network.go`

</details>

<details><summary>internal/closeout: ReviewChanged has no test that calls it</summary>

`ReviewChanged` in `internal/closeout/closeout.go:300` (package `github.com/albertcbrown/ard/internal/closeout`, exported).

- Statements run by the module's tests: 10 of 14
- Named by a test: no

Fixed when a test in this module calls it by name, and the module's tests execute it. Measured with `go test -coverpkg=./... ./...` in module `.` using go1.27.4.

Files: `internal/closeout/closeout.go`

</details>

